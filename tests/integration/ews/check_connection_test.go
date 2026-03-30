package ews_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ewsadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/ews"
)

func TestCheckConnectionUsesGetFolderOnCalendar(t *testing.T) {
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
    <m:GetFolderResponse xmlns:m="http://schemas.microsoft.com/exchange/services/2006/messages">
      <m:ResponseMessages>
        <m:GetFolderResponseMessage ResponseClass="Success"/>
      </m:ResponseMessages>
    </m:GetFolderResponse>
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

	if err := client.CheckConnection(context.Background()); err != nil {
		t.Fatalf("expected EWS connectivity check to succeed, got %v", err)
	}

	if !strings.Contains(receivedBody, "GetFolder") {
		t.Fatalf("expected GetFolder SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, `DistinguishedFolderId Id="calendar"`) {
		t.Fatalf("expected calendar distinguished folder in SOAP request, got %q", receivedBody)
	}

	if !strings.Contains(receivedBody, "user@example.com") {
		t.Fatalf("expected mailbox in SOAP request, got %q", receivedBody)
	}
}
