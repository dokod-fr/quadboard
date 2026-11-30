package http

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/dokod-fr/quadboard/internal/config"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func TestServerRunStopsOnCancel(t *testing.T) {
	cfg := config.Config{Server: config.ServerConfig{Address: freeAddr(t), ReadTimeout: 5, WriteTimeout: 5}}
	server := NewServer(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- server.Run(ctx) }()

	// Wait until the server answers.
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err := http.Get("http://" + cfg.Server.Address)
		if err == nil {
			_ = resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Server did not start: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Expected a clean shutdown, got %v", err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}
}

func TestServerRunReturnsListenError(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()

	cfg := config.Config{Server: config.ServerConfig{Address: l.Addr().String()}}
	err = NewServer(cfg, http.NotFoundHandler()).Run(context.Background())
	if err == nil {
		t.Fatal("Expected an error when the address is already in use")
	}
}
