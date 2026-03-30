package component

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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
		if err == nil {
			t.Fatalf("expected healthcheck without integration config to fail, got output %q", output)
		}

		if !strings.Contains(string(output), "healthcheck requires TickTick access token and full EWS configuration") {
			t.Fatalf("expected strict healthcheck config error, got %q", output)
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

func TestCLIHealthcheckValidatesTickTickAndEWSConnectivity(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)

	var tickTickCalls int
	tickTickServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tickTickCalls++
		if r.URL.Path != "/project" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `[]`)
	}))
	defer tickTickServer.Close()

	var ewsCalls int
	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ewsCalls++

		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		if !strings.Contains(string(bodyBytes), "GetFolder") {
			t.Fatalf("expected EWS healthcheck to use GetFolder, got %q", bodyBytes)
		}

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:GetFolderResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:GetFolderResponseMessage ResponseClass="Success"/>
      </m:ResponseMessages>
    </m:GetFolderResponse>
  </s:Body>
</s:Envelope>`)
	}))
	defer ewsServer.Close()

	cmd := exec.Command("go", "run", "./cmd/bridge", "healthcheck")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(),
		"BRIDGE_SQLITE_PATH="+filepath.Join(t.TempDir(), "bridge.db"),
		"BRIDGE_TICKTICK_BASE_URL="+tickTickServer.URL,
		"BRIDGE_TICKTICK_ACCESS_TOKEN=token-123",
		"BRIDGE_EWS_BASE_URL="+ewsServer.URL,
		"BRIDGE_EWS_USERNAME=user",
		"BRIDGE_EWS_PASSWORD=password",
		"BRIDGE_EWS_DOMAIN=DOMAIN",
		"BRIDGE_EWS_MAILBOX=user@example.com",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected healthcheck with valid integrations to succeed, got %v\n%s", err, output)
	}

	if strings.TrimSpace(string(output)) != "ok" {
		t.Fatalf("expected healthcheck to print ok, got %q", output)
	}

	if tickTickCalls != 1 {
		t.Fatalf("expected one TickTick probe request, got %d", tickTickCalls)
	}

	if ewsCalls != 1 {
		t.Fatalf("expected one EWS probe request, got %d", ewsCalls)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to determine current filename")
	}

	return filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
}
