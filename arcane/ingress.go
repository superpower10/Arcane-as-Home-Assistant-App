package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	supervisorIP = "172.30.32.2"
	cookiePrefix = "arcane-ingress-"
	maxAssetSize = 16 << 20
)

var (
	ingressPath = regexp.MustCompile(`^/api/hassio_ingress/[A-Za-z0-9_-]+$`)
	svelteBase  = regexp.MustCompile(`(__sveltekit_[[:alnum:]_]+\s*=\s*\{\s*base:\s*)""`)
	assetURL    = regexp.MustCompile(`(["'\x60]|url\()(/(?:_app/|api/|service-worker\.js\b|app\.webmanifest\b))`)
	moduleURL   = regexp.MustCompile(`(["'\x60])(/(?:_app/|api/app/images/|service-worker\.js\b))`)
	loginURL    = regexp.MustCompile(`(window\.location\.replace\(\x60)(/login\?redirect=)`)
	authPages   = regexp.MustCompile(`\[[\x60"]/login[\x60"],[\x60"]/logout[\x60"],[\x60"]/oidc[\x60"],[\x60"]/auth/oidc[\x60"],[\x60"]/mobile/passkey[\x60"]\]`)
)

func mountedPath(value, prefix string) string {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") &&
		value != prefix && !strings.HasPrefix(value, prefix+"/") {
		return prefix + value
	}
	return value
}

func scopeCookies(response *http.Response, prefix string) {
	cookies := response.Cookies()
	response.Header.Del("Set-Cookie")
	for _, cookie := range cookies {
		name := cookie.Name
		if strings.HasPrefix(name, "__Host-") || strings.HasPrefix(name, "__Secure-") {
			// A browser requires Path=/ for __Host- cookies. Preserve Secure
			// under a new name so Arcane credentials stay scoped to Ingress.
			name = "__Secure-" + cookiePrefix + name
		} else {
			name = cookiePrefix + name
		}
		cookie.Name = name
		cookie.Domain = ""
		if cookie.Path == "" {
			cookie.Path = "/"
		}
		cookie.Path = mountedPath(cookie.Path, prefix)
		response.Header.Add("Set-Cookie", cookie.String())
	}
}

func copyArcaneCookies(out, in *http.Request) {
	out.Header.Del("Cookie")
	for _, cookie := range in.Cookies() {
		name := cookie.Name
		switch {
		case strings.HasPrefix(name, "__Secure-"+cookiePrefix):
			name = strings.TrimPrefix(name, "__Secure-"+cookiePrefix)
		case strings.HasPrefix(name, cookiePrefix):
			name = strings.TrimPrefix(name, cookiePrefix)
		default:
			continue
		}
		out.AddCookie(&http.Cookie{Name: name, Value: cookie.Value, Quoted: cookie.Quoted})
	}
}

func rewriteAsset(response *http.Response, prefix string) error {
	if response.Request.Method == http.MethodHead || response.StatusCode != http.StatusOK {
		return nil
	}
	contentType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	resource := response.Request.URL.Path
	if resource == "/api" || strings.HasPrefix(resource, "/api/") {
		return nil
	}
	switch {
	case contentType == "text/html", contentType == "text/css":
	case strings.HasPrefix(resource, "/_app/") && strings.HasSuffix(resource, ".js"):
	case resource == "/service-worker.js", resource == "/app.webmanifest":
	default:
		return nil
	}
	if response.Header.Get("Content-Encoding") != "" {
		return errors.New("Arcane returned an encoded asset despite the proxy requesting identity")
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxAssetSize+1))
	if err != nil {
		return err
	}
	if len(data) > maxAssetSize {
		return fmt.Errorf("Arcane asset exceeds %d bytes", maxAssetSize)
	}
	mount := []byte(`${1}` + prefix + `${2}`)
	if strings.HasSuffix(resource, ".js") {
		data = moduleURL.ReplaceAll(data, mount)
		data = loginURL.ReplaceAll(data, mount)
		data = authPages.ReplaceAllFunc(data, func(paths []byte) []byte {
			for _, quote := range []string{"\"", "`"} {
				paths = bytes.ReplaceAll(paths, []byte(quote+"/"), []byte(quote+prefix+"/"))
			}
			return paths
		})
	} else {
		data = assetURL.ReplaceAll(data, mount)
	}
	if contentType == "text/html" {
		data = svelteBase.ReplaceAll(data, []byte(`${1}"`+prefix+`"`))
		data = bytes.Replace(data, []byte("<head>"), []byte(`<head><script src="`+prefix+`/__arcane_ingress.js"></script>`), 1)
	}
	if resource == "/service-worker.js" {
		response.Header.Set("Service-Worker-Allowed", prefix+"/")
	}
	response.Header.Del("ETag")
	response.Header.Del("Last-Modified")
	response.Header.Set("Cache-Control", "no-store")
	response.Header.Set("Content-Length", strconv.Itoa(len(data)))
	response.ContentLength = int64(len(data))
	response.Body = io.NopCloser(bytes.NewReader(data))
	return nil
}

const script = `(() => {
  const prefix = new URL(document.currentScript.src).pathname.replace(/\/[^/]+$/, "");
  const arcane = (value) => {
    const url = new URL(value, window.location.href);
    if (url.host === window.location.host &&
        (url.pathname === "/api" || url.pathname.startsWith("/api/")) &&
        !url.pathname.startsWith("/api/hassio_ingress/")) {
      url.pathname = prefix + url.pathname;
      return url.href;
    }
    return value;
  };
  const fetch = window.fetch;
  window.fetch = (input, options) => {
    if (input instanceof Request) {
      const url = arcane(input.url);
      if (url !== input.url) input = new Request(url, input);
    } else {
      input = arcane(input);
    }
    return fetch.call(window, input, options);
  };
  window.WebSocket = class extends window.WebSocket {
    constructor(url, protocols) { super(arcane(url), protocols); }
  };
})();`

func ingressHandler(upstream *url.URL, allowedIP string) http.Handler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(upstream)
			// Keep the incoming Host and Origin so Arcane can validate the
			// same-origin request. The Supervisor is the only allowed peer.
			req.Out.Host = req.In.Host
			req.SetXForwarded()
			if proto := req.In.Header.Get("X-Forwarded-Proto"); proto == "https" || proto == "http" {
				req.Out.Header.Set("X-Forwarded-Proto", proto)
			}
			req.Out.Header.Del("If-None-Match")
			req.Out.Header.Del("If-Modified-Since")
			req.Out.Header.Set("Accept-Encoding", "identity")
			copyArcaneCookies(req.Out, req.In)
		},
		ModifyResponse: func(response *http.Response) error {
			prefix := response.Request.Header.Get("X-Ingress-Path")
			if location := response.Header.Get("Location"); location != "" {
				response.Header.Set("Location", mountedPath(location, prefix))
			}
			scopeCookies(response, prefix)
			return rewriteAsset(response, prefix)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		prefix := r.Header.Get("X-Ingress-Path")
		if err != nil || host != allowedIP || !ingressPath.MatchString(prefix) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			http.Redirect(w, r, prefix+"/login", http.StatusTemporaryRedirect)
			return
		}
		if r.URL.Path == "/__arcane_ingress.js" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = io.WriteString(w, script)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}
