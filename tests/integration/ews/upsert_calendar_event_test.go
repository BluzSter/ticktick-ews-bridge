package ews_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ewsadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ews"
	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

func TestUpsertCalendarEventCreatesItemAndParsesEventID(t *testing.T) {
	t.Parallel()

	var receivedAuthorization string
	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuthorization = r.Header.Get("Authorization")
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected request body to be readable, got %v", err)
		}
		receivedBody = string(bodyBytes)

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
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
</s:Envelope>`))
	}))
	defer server.Close()

	client, err := ewsadapter.NewClient(ewsadapter.Config{
		BaseURL:  server.URL,
		Username: "user",
		Password: "password",
		Domain:   "DOMAIN",
		Mailbox:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected EWS client to be created, got %v", err)
	}

	task := domainsync.PlannedTask{
		ID:          "ticktick-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	ref, err := client.UpsertCalendarEvent(context.Background(), task, nil)
	if err != nil {
		t.Fatalf("expected EWS upsert to succeed, got %v", err)
	}

	if ref.EventID != "ews-event-1" {
		t.Fatalf("expected parsed event id ews-event-1, got %q", ref.EventID)
	}

	if receivedAuthorization == "" {
		t.Fatal("expected authorization header to be present")
	}

	if !strings.Contains(receivedBody, "CreateItem") {
		t.Fatalf("expected CreateItem SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, "Prepare roadmap") {
		t.Fatalf("expected task title in SOAP request, got %q", receivedBody)
	}
}

func TestUpsertCalendarEventUpdatesExistingItem(t *testing.T) {
	t.Parallel()

	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected request body to be readable, got %v", err)
		}
		receivedBody = string(bodyBytes)

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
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
</s:Envelope>`))
	}))
	defer server.Close()

	client, err := ewsadapter.NewClient(ewsadapter.Config{
		BaseURL:  server.URL,
		Username: "user",
		Password: "password",
		Domain:   "DOMAIN",
		Mailbox:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected EWS client to be created, got %v", err)
	}

	task := domainsync.PlannedTask{
		ID:          "ticktick-1",
		Title:       "Prepare updated roadmap",
		Description: "Draft updated Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 11, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 12, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	ref, err := client.UpsertCalendarEvent(context.Background(), task, &domainsync.CalendarEventRef{
		EventID:   "ews-event-1",
		ChangeKey: "change-key-1",
	})
	if err != nil {
		t.Fatalf("expected EWS update to succeed, got %v", err)
	}

	if ref.ChangeKey != "change-key-2" {
		t.Fatalf("expected updated change key change-key-2, got %q", ref.ChangeKey)
	}

	if !strings.Contains(receivedBody, "UpdateItem") {
		t.Fatalf("expected UpdateItem SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, "Prepare updated roadmap") {
		t.Fatalf("expected updated title in SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, `MessageDisposition="SaveOnly"`) {
		t.Fatalf("expected SaveOnly message disposition in UpdateItem request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, `SendMeetingInvitationsOrCancellations="SendToNone"`) {
		t.Fatalf("expected SendToNone invitations mode in UpdateItem request, got %q", receivedBody)
	}

	if strings.Contains(receivedBody, `BodyType=""`) {
		t.Fatalf("expected UpdateItem request to omit empty body payloads, got %q", receivedBody)
	}
}

func TestCancelCalendarEventDeletesExistingItem(t *testing.T) {
	t.Parallel()

	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("expected request body to be readable, got %v", err)
		}
		receivedBody = string(bodyBytes)

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <m:DeleteItemResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:DeleteItemResponseMessage ResponseClass="Success"/>
      </m:ResponseMessages>
    </m:DeleteItemResponse>
  </s:Body>
</s:Envelope>`))
	}))
	defer server.Close()

	client, err := ewsadapter.NewClient(ewsadapter.Config{
		BaseURL:  server.URL,
		Username: "user",
		Password: "password",
		Domain:   "DOMAIN",
		Mailbox:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected EWS client to be created, got %v", err)
	}

	if err := client.CancelCalendarEvent(context.Background(), domainsync.CalendarEventRef{
		EventID:   "ews-event-1",
		ChangeKey: "change-key-2",
	}); err != nil {
		t.Fatalf("expected EWS delete to succeed, got %v", err)
	}

	if !strings.Contains(receivedBody, "DeleteItem") {
		t.Fatalf("expected DeleteItem SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, "ews-event-1") {
		t.Fatalf("expected event id in delete SOAP request, got %q", receivedBody)
	}
}
