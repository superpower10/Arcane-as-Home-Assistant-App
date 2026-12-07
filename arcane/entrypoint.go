package main

import (
	"errors"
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

func run() int {
	listener, err := net.Listen("tcp", ":8099")
	if err != nil {
		log.Printf("Arcane Ingress: %v", err)
		return 1
	}
	defer listener.Close()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)

	command := exec.Command("/app/arcane", os.Args[1:]...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		log.Print(err)
		return 1
	}
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()

	upstream := &url.URL{Scheme: "http", Host: "127.0.0.1:3552"}
	server := &http.Server{
		Handler:           ingressHandler(upstream, supervisorIP),
		ReadHeaderTimeout: 5 * time.Second,
	}
	defer server.Close()
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Arcane Ingress: %v", err)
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
