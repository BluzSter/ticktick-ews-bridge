package component

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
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

func TestCLISyncOnceCreatesEWSCalendarEventAndSkipsOnRerun(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer := newTickTickFixtureServer(t, root)

	var (
		mu             sync.Mutex
		createRequests int
	)

	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := ioReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		mu.Lock()
		createRequests++
		mu.Unlock()

		body := string(bodyBytes)
		if !strings.Contains(body, "CreateItem") {
			t.Fatalf("expected CreateItem SOAP request, got %q", body)
		}

		if !strings.Contains(body, "Prepare roadmap") {
			t.Fatalf("expected TickTick task title in SOAP request, got %q", body)
		}

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:CreateItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:CreateItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
            </t:CalendarItem>
          </m:Items>
        </m:CreateItemResponseMessage>
      </m:ResponseMessages>
    </m:CreateItemResponse>
  </s:Body>
</s:Envelope>`)
	}))
	defer ewsServer.Close()

	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")

	firstOutput := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(firstOutput, "created=1") {
		t.Fatalf("expected first run to create one event, got %q", firstOutput)
	}

	if !strings.Contains(firstOutput, "ews_event_id=ews-event-1") {
		t.Fatalf("expected first run to include created event id, got %q", firstOutput)
	}

	secondOutput := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(secondOutput, "created=0") || !strings.Contains(secondOutput, "skipped=1") {
		t.Fatalf("expected second run to skip existing mapping, got %q", secondOutput)
	}

	mu.Lock()
	defer mu.Unlock()
	if createRequests != 1 {
		t.Fatalf("expected exactly one EWS create request across reruns, got %d", createRequests)
	}
}

func TestCLISyncOnceUpdatesExistingEWSCalendarEventWhenTaskChanges(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer, setProjectData := newMutableTickTickFixtureServer(t, root)

	var (
		mu             sync.Mutex
		createRequests int
		updateRequests int
	)

	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := ioReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		body := string(bodyBytes)
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch {
		case strings.Contains(body, "CreateItem"):
			createRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:CreateItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:CreateItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
            </t:CalendarItem>
          </m:Items>
        </m:CreateItemResponseMessage>
      </m:ResponseMessages>
    </m:CreateItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "UpdateItem"):
			updateRequests++
			if !strings.Contains(body, "Prepare updated roadmap") {
				t.Fatalf("expected updated title in UpdateItem request, got %q", body)
			}
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:UpdateItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:UpdateItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-2"/>
            </t:CalendarItem>
          </m:Items>
        </m:UpdateItemResponseMessage>
      </m:ResponseMessages>
    </m:UpdateItemResponse>
  </s:Body>
</s:Envelope>`)
		default:
			t.Fatalf("unexpected EWS request %q", body)
		}
	}))
	defer ewsServer.Close()

	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")
	runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	setProjectData(updatedProjectDataJSON())

	secondOutput := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(secondOutput, "updated=1") {
		t.Fatalf("expected second run to update one event, got %q", secondOutput)
	}

	thirdOutput := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(thirdOutput, "updated=0") || !strings.Contains(thirdOutput, "skipped=1") {
		t.Fatalf("expected third run to skip unchanged mapping, got %q", thirdOutput)
	}

	mu.Lock()
	defer mu.Unlock()
	if createRequests != 1 {
		t.Fatalf("expected exactly one EWS create request, got %d", createRequests)
	}

	if updateRequests != 1 {
		t.Fatalf("expected exactly one EWS update request, got %d", updateRequests)
	}
}

func TestCLISyncOnceDeletesMappedEWSCalendarEventWhenTaskDisappears(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer, setProjectData := newMutableTickTickFixtureServer(t, root)

	var (
		mu             sync.Mutex
		createRequests int
		deleteRequests int
	)

	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := ioReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		body := string(bodyBytes)
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch {
		case strings.Contains(body, "CreateItem"):
			createRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:CreateItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:CreateItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
            </t:CalendarItem>
          </m:Items>
        </m:CreateItemResponseMessage>
      </m:ResponseMessages>
    </m:CreateItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "DeleteItem"):
			deleteRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:DeleteItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:DeleteItemResponseMessage ResponseClass="Success"/>
      </m:ResponseMessages>
    </m:DeleteItemResponse>
  </s:Body>
</s:Envelope>`)
		default:
			t.Fatalf("unexpected EWS request %q", body)
		}
	}))
	defer ewsServer.Close()

	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")
	runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	setProjectData(emptyProjectDataJSON())

	secondOutput := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(secondOutput, "deleted=1") {
		t.Fatalf("expected second run to delete one event, got %q", secondOutput)
	}

	mu.Lock()
	defer mu.Unlock()
	if createRequests != 1 {
		t.Fatalf("expected exactly one EWS create request, got %d", createRequests)
	}

	if deleteRequests != 1 {
		t.Fatalf("expected exactly one EWS delete request, got %d", deleteRequests)
	}
}

type syncOnceEnv struct {
	sqlitePath          string
	tickTickBaseURL     string
	tickTickAccessToken string
	ewsBaseURL          string
	ewsUsername         string
	ewsPassword         string
	ewsDomain           string
	ewsMailbox          string
}

func runSyncOnce(t *testing.T, root string, env syncOnceEnv) string {
	t.Helper()

	cmd := exec.Command("go", "run", "./cmd/bridge", "sync", "once")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(),
		"BRIDGE_SQLITE_PATH="+env.sqlitePath,
		"BRIDGE_TICKTICK_BASE_URL="+env.tickTickBaseURL,
		"BRIDGE_TICKTICK_ACCESS_TOKEN="+env.tickTickAccessToken,
		"BRIDGE_EWS_BASE_URL="+env.ewsBaseURL,
		"BRIDGE_EWS_USERNAME="+env.ewsUsername,
		"BRIDGE_EWS_PASSWORD="+env.ewsPassword,
		"BRIDGE_EWS_DOMAIN="+env.ewsDomain,
		"BRIDGE_EWS_MAILBOX="+env.ewsMailbox,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected sync once to succeed, got %v\n%s", err, output)
	}

	return string(output)
}

func newTickTickFixtureServer(t *testing.T, root string) *httptest.Server {
	t.Helper()

	projectsFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "projects.json"))
	if err != nil {
		t.Fatalf("expected projects fixture to load, got %v", err)
	}

	projectDataFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "project_data.json"))
	if err != nil {
		t.Fatalf("expected project data fixture to load, got %v", err)
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
}

func newMutableTickTickFixtureServer(t *testing.T, root string) (*httptest.Server, func(string)) {
	t.Helper()

	projectsFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "projects.json"))
	if err != nil {
		t.Fatalf("expected projects fixture to load, got %v", err)
	}

	projectDataFixture, err := os.ReadFile(filepath.Join(root, "tests", "fixtures", "ticktick", "project_data.json"))
	if err != nil {
		t.Fatalf("expected project data fixture to load, got %v", err)
	}

	var (
		mu          sync.RWMutex
		projectData = string(projectDataFixture)
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/project":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(projectsFixture)
		case "/project/project-1/data":
			w.Header().Set("Content-Type", "application/json")
			mu.RLock()
			current := projectData
			mu.RUnlock()
			_, _ = io.WriteString(w, current)
		default:
			http.NotFound(w, r)
		}
	}))

	return server, func(next string) {
		mu.Lock()
		projectData = next
		mu.Unlock()
	}
}

func ioReadAll(body io.ReadCloser) ([]byte, error) {
	defer body.Close()
	return io.ReadAll(body)
}

func updatedProjectDataJSON() string {
	return `{
  "project": {
    "id": "project-1",
    "name": "Calendar"
  },
  "tasks": [
    {
      "id": "task-scheduled",
      "projectId": "project-1",
      "title": "Prepare updated roadmap",
      "content": "Draft updated Q2 milestones",
      "startDate": "2026-03-31T11:00:00+03:00",
      "dueDate": "2026-03-31T12:00:00+03:00",
      "timeZone": "Europe/Moscow"
    }
  ]
}`
}

func emptyProjectDataJSON() string {
	return `{
  "project": {
    "id": "project-1",
    "name": "Calendar"
  },
  "tasks": []
}`
}
