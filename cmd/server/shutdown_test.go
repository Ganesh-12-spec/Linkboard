package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGracefulShutdownWaitsForActiveRequest(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	requestFinished := make(chan struct{})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)

		<-releaseRequest

		w.WriteHeader(http.StatusOK)
		close(requestFinished)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	go func() {
		resp, err := http.Get(server.URL)
		if err != nil {
			return
		}
		defer resp.Body.Close()
	}()

	<-requestStarted

	shutdownDone := make(chan error, 1)

	go func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		shutdownDone <- server.Config.Shutdown(ctx)
	}()

	select {
	case err := <-shutdownDone:
		t.Fatalf("shutdown returned before active request finished: %v", err)
	case <-time.After(100 * time.Millisecond):
		// Shutdown is waiting for the active request.
	}

	close(releaseRequest)

	select {
	case <-requestFinished:
	case <-time.After(2 * time.Second):
		t.Fatal("active request did not finish")
	}

	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("unexpected shutdown error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown did not finish")
	}
}
