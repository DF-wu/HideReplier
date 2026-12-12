package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeDrainsActiveRequest(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	listening := make(chan string, 1)
	draining := make(chan struct{})
	done := make(chan struct{})
	var serveErr error
	server := &http.Server{
		Addr: "127.0.0.1:0",
		BaseContext: func(l net.Listener) context.Context {
			listening <- l.Addr().String()
			return context.Background()
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			stop()
			select {
			case <-draining:
			case <-r.Context().Done():
				return
			}
			// The listener has closed but this handler still needs the store.
			select {
			case <-done:
				w.WriteHeader(http.StatusInternalServerError)
			case <-time.After(30 * time.Millisecond):
				w.WriteHeader(http.StatusNoContent)
			}
		}),
	}
	server.RegisterOnShutdown(func() { close(draining) })
	defer server.Close()
	go func() {
		serveErr = serve(ctx, server)
		close(done)
	}()

	var addr string
	select {
	case addr = <-listening:
	case <-done:
		t.Fatalf("startup: %v", serveErr)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("serve returned before the active request finished (status %d)", resp.StatusCode)
	}
	select {
	case <-done:
		if serveErr != nil {
			t.Fatal(serveErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown did not finish")
	}
}
