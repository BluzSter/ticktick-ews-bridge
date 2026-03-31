package ews_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ewsadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/ews"
)

func TestFindCalendarEventCandidatesReturnsCalendarItems(t *testing.T) {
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

	candidates, err := client.FindCalendarEventCandidates(
		context.Background(),
		time.Date(2026, 3, 31, 0, 0, 0, 0, time.FixedZone("", 3*60*60)),
		time.Date(2026, 4, 1, 0, 0, 0, 0, time.FixedZone("", 3*60*60)),
	)
	if err != nil {
		t.Fatalf("expected candidate lookup to succeed, got %v", err)
	}

	if !strings.Contains(receivedBody, "CalendarView") {
		t.Fatalf("expected FindItem CalendarView request, got %q", receivedBody)
	}

	if strings.Contains(receivedBody, "QueryString") {
		t.Fatalf("expected CalendarView request without QueryString, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, `StartDate="2026-03-31T00:00:00+03:00"`) {
		t.Fatalf("expected CalendarView start boundary in SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, `EndDate="2026-04-01T00:00:00+03:00"`) {
		t.Fatalf("expected CalendarView end boundary in SOAP request, got %q", receivedBody)
	}

	if len(candidates) != 1 {
		t.Fatalf("expected one candidate, got %d", len(candidates))
	}

	if candidates[0].EventID != "ews-event-1" || candidates[0].ChangeKey != "change-key-1" {
		t.Fatalf("expected parsed event ref, got %+v", candidates[0])
	}

	if candidates[0].Title != "Prepare roadmap" || candidates[0].Description != "Draft Q2 milestones" {
		t.Fatalf("expected candidate text fields to be parsed, got %+v", candidates[0])
	}

	if !candidates[0].StartAt.Equal(time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("", 3*60*60))) {
		t.Fatalf("expected candidate start time to be parsed, got %v", candidates[0].StartAt)
	}

	if !strings.Contains(receivedBody, "FindItem") {
		t.Fatalf("expected FindItem SOAP request, got %q", receivedBody)
	}

}

func TestFindCalendarEventCandidatesParsesMultipleCandidates(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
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
                <t:Body BodyType="Text">Draft alternative Q2 milestones</t:Body>
                <t:Start>2026-03-31T09:00:00+03:00</t:Start>
                <t:End>2026-03-31T11:00:00+03:00</t:End>
              </t:CalendarItem>
            </t:Items>
          </m:RootFolder>
        </m:FindItemResponseMessage>
      </m:ResponseMessages>
    </m:FindItemResponse>
  </s:Body>
</s:Envelope>`))
	}))
	defer server.Close()

	client, err := ewsadapter.NewClient(ewsadapter.Config{
		BaseURL:  server.URL,
		Username: "user",
		Password: "password",
		Mailbox:  "user@example.com",
	})
	if err != nil {
		t.Fatalf("expected EWS client to be created, got %v", err)
	}

	candidates, err := client.FindCalendarEventCandidates(
		context.Background(),
		time.Date(2026, 3, 31, 0, 0, 0, 0, time.FixedZone("", 3*60*60)),
		time.Date(2026, 4, 1, 0, 0, 0, 0, time.FixedZone("", 3*60*60)),
	)
	if err != nil {
		t.Fatalf("expected candidate lookup to succeed, got %v", err)
	}

	if len(candidates) != 2 {
		t.Fatalf("expected two candidates, got %d", len(candidates))
	}
}
