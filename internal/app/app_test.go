package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeDrainsActiveRequest(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	requestCtx, releaseRequest := context.WithCancel(t.Context())
	defer releaseRequest()

	requestStarted := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(requestStarted)
		<-requestCtx.Done()
		_, _ = io.WriteString(w, "finished")
	})}
	shutdownStarted := make(chan struct{})
	server.RegisterOnShutdown(func() { close(shutdownStarted) })

	serverDone := make(chan error, 1)
	go func() { serverDone <- serve(ctx, server, listener) }()

	requestDone := make(chan error, 1)
	go func() {
		client := &http.Client{Timeout: 5 * time.Second}
		response, err := client.Get("http://" + listener.Addr().String())
		if err != nil {
			requestDone <- err
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err == nil && (response.StatusCode != http.StatusOK || string(body) != "finished") {
			err = fmt.Errorf("request returned %d %q", response.StatusCode, body)
		}
		requestDone <- err
	}()

	waitForSignal(t, requestStarted, "request to start")
	cancel()
	waitForSignal(t, shutdownStarted, "shutdown to start")
	select {
	case err := <-serverDone:
		t.Fatalf("server returned before the active request completed: %v", err)
	default:
	}

	releaseRequest()
	if err := <-requestDone; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after the request completed")
	}
}

func waitForSignal(t *testing.T, signal <-chan struct{}, event string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", event)
	}
}
