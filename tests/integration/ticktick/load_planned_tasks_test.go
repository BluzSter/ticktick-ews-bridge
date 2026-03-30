package ticktick_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	ticktickadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ticktick"
)

func TestLoadPlannedTasksReadsProjectsAndFiltersScheduledTasks(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	projectsFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "projects.json"))
	if err != nil {
		t.Fatalf("expected projects fixture to load, got %v", err)
	}

	projectDataFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "project_data.json"))
	if err != nil {
		t.Fatalf("expected project data fixture to load, got %v", err)
	}

	var authHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")

		switch r.URL.Path {
		case "/project":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(projectsFixture)
		case "/project/project-1/data":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(projectDataFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := ticktickadapter.NewClient(server.URL, "token-123")
	if err != nil {
		t.Fatalf("expected client to be created, got %v", err)
	}

	loader := ticktickadapter.NewPlannedTaskReader(client)
	tasks, err := loader.LoadPlannedTasks(context.Background())
	if err != nil {
		t.Fatalf("expected loading planned tasks to succeed, got %v", err)
	}

	if authHeader != "Bearer token-123" {
		t.Fatalf("expected bearer token auth, got %q", authHeader)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected one scheduled task, got %d", len(tasks))
	}

	if tasks[0].Title != "Prepare roadmap" {
		t.Fatalf("expected scheduled task title to be preserved, got %q", tasks[0].Title)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to determine current filename")
	}

	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", ".."))
	if !strings.Contains(root, "ticktick-ews-bridge") {
		t.Fatalf("unexpected repo root %q", root)
	}

	return root
}
