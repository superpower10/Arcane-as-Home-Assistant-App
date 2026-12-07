package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const supervisorAddress = "172.30.32.2"

var page = template.Must(template.New("sidebar").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Arcane</title>
<style>
  :root { color-scheme: light dark; font: 16px system-ui, sans-serif; }
  main { max-width: 32rem; margin: 3rem auto; padding: 0 1.25rem; }
  a { display: inline-block; padding: .7rem 1rem; border-radius: .5rem; background: #6634c4; color: white; text-decoration: none; }
  a[hidden] { display: none; }
</style>
<main>
  <h1>Arcane</h1>
  {{if .URL}}<a href="{{.URL}}" target="_blank" rel="noopener noreferrer">Open Arcane ↗</a>
  {{else if .Port}}<a id="open" data-port="{{.Port}}" target="_blank" rel="noopener noreferrer" hidden>Open Arcane ↗</a>
  <script src="launcher.js" defer></script>
  {{else}}<p>{{.Message}}</p>{{end}}
</main>
</html>`))

const launcher = `const link = document.getElementById("open");
const target = new URL("http://localhost/");
target.hostname = window.location.hostname;
target.port = link.dataset.port;
link.href = target.href;
link.hidden = false;`

type pageData struct {
	URL     string
	Port    int
	Message string
}

func mappedPort(ctx context.Context, client *http.Client, token string) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://supervisor/addons/self/info", nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("Supervisor returned HTTP %d", response.StatusCode)
	}

	var info struct {
		Data struct {
			Network map[string]int `json:"network"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&info); err != nil {
		return 0, err
	}
	return info.Data.Network["3552/tcp"], nil
}

func sidebar(token, appURL string, client *http.Client) http.Handler {
	publicURL, err := url.Parse(appURL)
	hasPublicURL := err == nil && publicURL.Hostname() != "" &&
		(publicURL.Scheme == "http" || publicURL.Scheme == "https") && publicURL.User == nil

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data := pageData{}
		if hasPublicURL {
			data.URL = publicURL.String()
		} else {
			port, err := mappedPort(r.Context(), client, token)
			switch {
			case err != nil:
				log.Printf("Arcane sidebar: %v", err)
				data.Message = "Could not read the Arcane port. Reload this page to try again."
			case port < 1 || port > 65535:
				data.Message = "Enable the Arcane port or configure a public URL in the app settings."
			default:
				data.Port = port
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, data); err != nil {
			log.Printf("Arcane sidebar: %v", err)
		}
	})
	mux.HandleFunc("GET /launcher.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = io.WriteString(w, launcher)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || host != supervisorAddress {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}

func run() int {
	listener, err := net.Listen("tcp", ":8099")
	if err != nil {
		log.Printf("Arcane sidebar: %v", err)
		return 1
	}
	defer listener.Close()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)

	command := exec.Command("./arcane", os.Args[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		log.Print(err)
		return 1
	}
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()

	client := &http.Client{
		Timeout: 3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	server := &http.Server{
		Handler:           sidebar(os.Getenv("SUPERVISOR_TOKEN"), os.Getenv("ARCANE_APP_URL"), client),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      5 * time.Second,
	}
	defer server.Close()
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Arcane sidebar: %v", err)
			_ = command.Process.Signal(syscall.SIGTERM)
		}
	}()

	select {
	case err = <-exited:
	case sig := <-signals:
		_ = command.Process.Signal(sig)
		err = <-exited
	}
	if err != nil {
		log.Print(err)
		var status *exec.ExitError
		if errors.As(err, &status) && status.ExitCode() > 0 {
			return status.ExitCode()
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
