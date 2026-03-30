package component

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLISyncOnceDryRunPrintsNormalizedTasks(t *testing.T) {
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

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	cmd := exec.Command("go", "run", "./cmd/bridge", "sync", "once")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(),
		"BRIDGE_SQLITE_PATH="+filepath.Join(t.TempDir(), "bridge.db"),
		"BRIDGE_TICKTICK_BASE_URL="+server.URL,
		"BRIDGE_TICKTICK_ACCESS_TOKEN=token-123",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected sync once dry-run to succeed, got %v\n%s", err, output)
	}

	text := string(output)
	if !strings.Contains(text, "sync completed") {
		t.Fatalf("expected sync summary in output, got %q", text)
	}

	if !strings.Contains(text, "Prepare roadmap") {
		t.Fatalf("expected task title in output, got %q", text)
	}

	if !strings.Contains(text, "start=2026-03-31T09:00:00+03:00") {
		t.Fatalf("expected explicit start time in output, got %q", text)
	}

	if !strings.Contains(text, "due=2026-03-31T10:00:00+03:00") {
		t.Fatalf("expected explicit due time in output, got %q", text)
	}
}
