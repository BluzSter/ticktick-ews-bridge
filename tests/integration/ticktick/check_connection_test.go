package ticktick_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	ticktickadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/ticktick"
)

func TestCheckConnectionReadsProjectsEndpoint(t *testing.T) {
	t.Parallel()

	var called bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/project" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	client, err := ticktickadapter.NewClient(server.URL, "token-123")
	if err != nil {
		t.Fatalf("expected client to be created, got %v", err)
	}

	if err := client.CheckConnection(context.Background()); err != nil {
		t.Fatalf("expected TickTick connectivity check to succeed, got %v", err)
	}

	if !called {
		t.Fatal("expected TickTick projects endpoint to be called")
	}
}
