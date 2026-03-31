package component

import (
	"context"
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
	"time"

	storeadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/store"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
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
		getRequests    int
	)

	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := ioReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		body := string(bodyBytes)
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch {
		case strings.Contains(body, "FindItem"):
			_, _ = fmt.Fprint(w, emptyFindItemResponseXML())
		case strings.Contains(body, "GetItem"):
			mu.Lock()
			getRequests++
			mu.Unlock()
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:GetItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:GetItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
            </t:CalendarItem>
          </m:Items>
        </m:GetItemResponseMessage>
      </m:ResponseMessages>
    </m:GetItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "CreateItem"):
			mu.Lock()
			createRequests++
			mu.Unlock()
			if !strings.Contains(body, "Prepare roadmap") {
				t.Fatalf("expected TickTick task title in SOAP request, got %q", body)
			}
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
		default:
			t.Fatalf("unexpected EWS request %q", body)
		}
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

	if getRequests != 1 {
		t.Fatalf("expected exactly one EWS get-item request across reruns, got %d", getRequests)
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
		getRequests    int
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
		case strings.Contains(body, "FindItem"):
			_, _ = fmt.Fprint(w, emptyFindItemResponseXML())
		case strings.Contains(body, "GetItem"):
			getRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:GetItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:GetItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="change-key-2"/>
            </t:CalendarItem>
          </m:Items>
        </m:GetItemResponseMessage>
      </m:ResponseMessages>
    </m:GetItemResponse>
  </s:Body>
</s:Envelope>`)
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

	if getRequests != 1 {
		t.Fatalf("expected exactly one EWS get-item request on unchanged rerun, got %d", getRequests)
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
		case strings.Contains(body, "FindItem"):
			_, _ = fmt.Fprint(w, emptyFindItemResponseXML())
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

func TestCLISyncOnceRelinksUnmappedTaskAgainstExistingEWSCalendarEvent(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer := newTickTickFixtureServer(t, root)
	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")

	seedExistingMapping(t, sqlitePath, domainsync.Mapping{
		TickTickTaskID: "task-existing",
		EWSEventID:     "ews-existing",
		EWSChangeKey:   "change-key-existing",
		ProjectID:      "project-1",
		Checksum:       "checksum-existing",
		LastSeenAt:     time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC),
		CreatedAt:      time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC),
		UpdatedAt:      time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC),
	})

	var (
		mu           sync.Mutex
		findRequests int
		updateCalls  int
		createCalls  int
		deleteCalls  int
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
		case strings.Contains(body, "FindItem"):
			findRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:FindItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:FindItemResponseMessage ResponseClass="Success">
          <m:RootFolder TotalItemsInView="1" IncludesLastItemInRange="true">
            <t:Items xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:CalendarItem>
                <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
                <t:Subject>Prepare roadmap</t:Subject>
                <t:Body BodyType="Text">Draft Q2 milestones</t:Body>
                <t:Start>2026-03-31T09:00:00+03:00</t:Start>
                <t:End>2026-03-31T10:00:00+03:00</t:End>
              </t:CalendarItem>
            </t:Items>
          </m:RootFolder>
        </m:FindItemResponseMessage>
      </m:ResponseMessages>
    </m:FindItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "UpdateItem"):
			updateCalls++
			if !strings.Contains(body, "Prepare roadmap") {
				t.Fatalf("expected relink update request to contain task title, got %q", body)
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
		case strings.Contains(body, "CreateItem"):
			createCalls++
			t.Fatalf("expected relink path to avoid CreateItem, got %q", body)
		case strings.Contains(body, "DeleteItem"):
			deleteCalls++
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

	output := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(output, "deduplicated=1") {
		t.Fatalf("expected relink run to report one deduplicated event, got %q", output)
	}

	mu.Lock()
	defer mu.Unlock()
	if findRequests != 1 {
		t.Fatalf("expected exactly one FindItem request, got %d", findRequests)
	}

	if updateCalls != 1 {
		t.Fatalf("expected exactly one UpdateItem request, got %d", updateCalls)
	}

	if createCalls != 0 {
		t.Fatalf("expected no CreateItem requests, got %d", createCalls)
	}

	if deleteCalls != 1 {
		t.Fatalf("expected stale seeded mapping to be deleted once, got %d", deleteCalls)
	}
}

func TestCLISyncOnceReportsAmbiguousCounterWhenMultipleStrongCandidatesExist(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer := newTickTickFixtureServer(t, root)
	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")

	var (
		mu           sync.Mutex
		findRequests int
		createCalls  int
		updateCalls  int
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
		case strings.Contains(body, "FindItem"):
			findRequests++
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:FindItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:FindItemResponseMessage ResponseClass="Success">
          <m:RootFolder TotalItemsInView="2" IncludesLastItemInRange="true">
            <t:Items xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:CalendarItem>
                <t:ItemId Id="ews-event-1" ChangeKey="change-key-1"/>
                <t:Subject>Prepare roadmap</t:Subject>
                <t:Body BodyType="Text">Draft Q2 milestones</t:Body>
                <t:Start>2026-03-31T09:00:00+03:00</t:Start>
                <t:End>2026-03-31T10:00:00+03:00</t:End>
              </t:CalendarItem>
              <t:CalendarItem>
                <t:ItemId Id="ews-event-2" ChangeKey="change-key-2"/>
                <t:Subject>Prepare roadmap</t:Subject>
                <t:Body BodyType="Text">Draft Q2 milestones</t:Body>
                <t:Start>2026-03-31T09:00:00+03:00</t:Start>
                <t:End>2026-03-31T10:00:00+03:00</t:End>
              </t:CalendarItem>
            </t:Items>
          </m:RootFolder>
        </m:FindItemResponseMessage>
      </m:ResponseMessages>
    </m:FindItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "CreateItem"):
			createCalls++
			t.Fatalf("expected ambiguous result to skip create, got %q", body)
		case strings.Contains(body, "UpdateItem"):
			updateCalls++
			t.Fatalf("expected ambiguous result to skip update, got %q", body)
		default:
			t.Fatalf("unexpected EWS request %q", body)
		}
	}))
	defer ewsServer.Close()

	output := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(output, "ambiguous=1") {
		t.Fatalf("expected summary to report one ambiguous task, got %q", output)
	}

	mu.Lock()
	defer mu.Unlock()
	if findRequests != 1 {
		t.Fatalf("expected candidate lookup to run once, got %d", findRequests)
	}

	if createCalls != 0 || updateCalls != 0 {
		t.Fatalf("expected ambiguous flow to avoid create and update, got create=%d update=%d", createCalls, updateCalls)
	}
}

func TestCLISyncOnceRelinkRefreshesEventRefBeforeRetryingUpdate(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	tickTickServer := newTickTickFixtureServer(t, root)
	sqlitePath := filepath.Join(t.TempDir(), "bridge.db")

	var (
		mu       sync.Mutex
		requests []string
	)

	ewsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := ioReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected EWS request body to be readable, got %v", err)
		}

		body := string(bodyBytes)
		mu.Lock()
		requests = append(requests, body)
		reqNum := len(requests)
		mu.Unlock()

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch {
		case strings.Contains(body, "FindItem"):
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:FindItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:FindItemResponseMessage ResponseClass="Success">
          <m:RootFolder TotalItemsInView="1" IncludesLastItemInRange="true">
            <t:Items xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:CalendarItem>
                <t:ItemId Id="ews-event-1" ChangeKey="stale-change-key"/>
                <t:Subject>Prepare roadmap</t:Subject>
                <t:Body BodyType="Text">Draft Q2 milestones</t:Body>
                <t:Start>2026-03-31T09:00:00+03:00</t:Start>
                <t:End>2026-03-31T10:00:00+03:00</t:End>
              </t:CalendarItem>
            </t:Items>
          </m:RootFolder>
        </m:FindItemResponseMessage>
      </m:ResponseMessages>
    </m:FindItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "UpdateItem") && reqNum == 2:
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:UpdateItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:UpdateItemResponseMessage ResponseClass="Error">
          <m:MessageText>The specified object was not found in the store.</m:MessageText>
          <m:ResponseCode>ErrorItemNotFound</m:ResponseCode>
        </m:UpdateItemResponseMessage>
      </m:ResponseMessages>
    </m:UpdateItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "GetItem"):
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:GetItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:GetItemResponseMessage ResponseClass="Success">
          <m:Items>
            <t:CalendarItem xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types">
              <t:ItemId Id="ews-event-1" ChangeKey="fresh-change-key"/>
            </t:CalendarItem>
          </m:Items>
        </m:GetItemResponseMessage>
      </m:ResponseMessages>
    </m:GetItemResponse>
  </s:Body>
</s:Envelope>`)
		case strings.Contains(body, "UpdateItem") && reqNum == 4:
			if !strings.Contains(body, `ChangeKey="fresh-change-key"`) {
				t.Fatalf("expected retried update to use refreshed change key, got %q", body)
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
			t.Fatalf("unexpected EWS request %q at sequence %d", body, reqNum)
		}
	}))
	defer ewsServer.Close()

	output := runSyncOnce(t, root, syncOnceEnv{
		sqlitePath:          sqlitePath,
		tickTickBaseURL:     tickTickServer.URL,
		tickTickAccessToken: "token-123",
		ewsBaseURL:          ewsServer.URL,
		ewsUsername:         "user",
		ewsPassword:         "password",
		ewsDomain:           "DOMAIN",
		ewsMailbox:          "user@example.com",
	})

	if !strings.Contains(output, "deduplicated=1") {
		t.Fatalf("expected refreshed relink run to report one deduplicated event, got %q", output)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 4 {
		t.Fatalf("expected FindItem -> UpdateItem -> GetItem -> UpdateItem sequence, got %d requests", len(requests))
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

func seedExistingMapping(t *testing.T, sqlitePath string, mapping domainsync.Mapping) {
	t.Helper()

	store, err := storeadapter.NewSQLiteMappingStore(sqlitePath)
	if err != nil {
		t.Fatalf("expected sqlite store to be created, got %v", err)
	}

	if err := store.SaveMapping(context.Background(), mapping); err != nil {
		t.Fatalf("expected mapping seed to succeed, got %v", err)
	}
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

func emptyFindItemResponseXML() string {
	return `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:FindItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:FindItemResponseMessage ResponseClass="Success">
          <m:RootFolder TotalItemsInView="0" IncludesLastItemInRange="true">
            <t:Items xmlns:t="http://schemas.microsoft.com/exchange/services/2006/types"></t:Items>
          </m:RootFolder>
        </m:FindItemResponseMessage>
      </m:ResponseMessages>
    </m:FindItemResponse>
  </s:Body>
</s:Envelope>`
}
