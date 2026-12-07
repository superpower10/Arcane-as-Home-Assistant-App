package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestIngressForwardsOnlyArcaneCookies(t *testing.T) {
	const prefix = "/api/hassio_ingress/test"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != "__Host-token=arcane" {
			t.Errorf("unexpected upstream cookies: %q", got)
		}
		http.SetCookie(w, &http.Cookie{Name: "__Host-token", Value: "arcane", Path: "/", Secure: true, HttpOnly: true})
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<head><link href="/_app/site.css"></head><script>__sveltekit_test = { base: "" };</script>`)
	}))
	defer upstream.Close()
	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	handler := ingressHandler(target, supervisorIP)
	request := httptest.NewRequest(http.MethodGet, "/login", nil)
	request.RemoteAddr = supervisorIP + ":12345"
	request.Header.Set("X-Ingress-Path", prefix)
	request.Header.Set("Cookie", "ingress_session=home-assistant; __Secure-arcane-ingress-__Host-token=arcane")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	result := recorder.Result()
	defer result.Body.Close()
	cookies := result.Cookies()
	if len(cookies) != 1 || cookies[0].Name != "__Secure-arcane-ingress-__Host-token" ||
		cookies[0].Path != prefix+"/" || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatal("Arcane session was not scoped to Ingress")
	}
	for _, needle := range []string{prefix + "/__arcane_ingress.js", prefix + "/_app/site.css", `base: "` + prefix + `"`} {
		if !strings.Contains(recorder.Body.String(), needle) {
			t.Errorf("the rendered HTML is missing %q", needle)
		}
	}
}

func TestIngressRequiresSupervisorAndValidPrefix(t *testing.T) {
	handler := ingressHandler(&url.URL{Scheme: "http", Host: "127.0.0.1:1"}, supervisorIP)
	for _, test := range []struct{ peer, prefix string }{
		{"172.30.33.4:12345", "/api/hassio_ingress/test"},
		{supervisorIP + ":12345", ""},
		{supervisorIP + ":12345", "/api/hassio_ingress/test/../other"},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = test.peer
		request.Header.Set("X-Ingress-Path", test.prefix)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusForbidden {
			t.Errorf("got %d for peer %s and prefix %q", recorder.Code, test.peer, test.prefix)
		}
	}
}
