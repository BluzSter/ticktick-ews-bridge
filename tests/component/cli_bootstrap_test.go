package component

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLIHealthcheckAndSyncOnceSmoke(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)

	t.Run("healthcheck", func(t *testing.T) {
		t.Parallel()

		cmd := exec.Command("go", "run", "./cmd/bridge", "healthcheck")
		cmd.Dir = root
		cmd.Env = append(cmd.Environ(), "BRIDGE_SQLITE_PATH="+filepath.Join(t.TempDir(), "bridge.db"))

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected healthcheck to succeed, got %v\n%s", err, output)
		}

		if strings.TrimSpace(string(output)) != "ok" {
			t.Fatalf("expected healthcheck to print ok, got %q", output)
		}
	})

	t.Run("sync once", func(t *testing.T) {
		t.Parallel()

		cmd := exec.Command("go", "run", "./cmd/bridge", "sync", "once")
		cmd.Dir = root
		cmd.Env = append(cmd.Environ(), "BRIDGE_SQLITE_PATH="+filepath.Join(t.TempDir(), "bridge.db"))

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("expected sync once to succeed, got %v\n%s", err, output)
		}

		if !strings.Contains(string(output), "sync completed") {
			t.Fatalf("expected sync once summary, got %q", output)
		}
	})
}

func repoRoot(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to determine current filename")
	}

	return filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
}
