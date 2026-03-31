package ews

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Azure/go-ntlmssp"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type Config struct {
	BaseURL  string
	Username string
	Password string
	Domain   string
	Mailbox  string
}

type Client struct {
	baseURL    string
	mailbox    string
	httpClient *http.Client
}

func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("ews base url is required")
	}

	transport := ntlmssp.Negotiator{
		RoundTripper: &basicAuthTransport{
			username: strings.TrimSpace(cfg.Username),
			password: strings.TrimSpace(cfg.Password),
			domain:   strings.TrimSpace(cfg.Domain),
			base:     http.DefaultTransport,
		},
	}

	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		mailbox: strings.TrimSpace(cfg.Mailbox),
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
	}, nil
}

func (c *Client) CheckConnection(ctx context.Context) error {
	body, err := xml.MarshalIndent(newGetFolderEnvelope(c.mailbox), "", "  ")
	if err != nil {
		return err
	}

	responseBody, err := c.doSOAP(ctx, body)
	if err != nil {
		return err
	}

	if !bytes.Contains(responseBody, []byte(`ResponseClass="Success"`)) {
		return fmt.Errorf("ews healthcheck did not return success response")
	}

	return nil
}

func (c *Client) UpsertCalendarEvent(ctx context.Context, task domainsync.PlannedTask, existing *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	if existing == nil {
		return c.createCalendarEvent(ctx, task)
	}

	return c.updateCalendarEvent(ctx, task, *existing)
}

func (c *Client) ResolveCalendarEventRef(ctx context.Context, eventID string) (domainsync.CalendarEventRef, bool, error) {
	ref, err := c.getCalendarEventRef(ctx, eventID)
	if err == nil {
		return ref, true, nil
	}

	if strings.Contains(err.Error(), "ErrorItemNotFound") {
		return domainsync.CalendarEventRef{}, false, nil
	}

	return domainsync.CalendarEventRef{}, false, err
}

func (c *Client) createCalendarEvent(ctx context.Context, task domainsync.PlannedTask) (domainsync.CalendarEventRef, error) {
	body, err := xml.MarshalIndent(newCreateItemEnvelope(c.mailbox, task), "", "  ")
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	responseBody, err := c.doSOAP(ctx, body)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	return parseItemID(responseBody)
}

func (c *Client) updateCalendarEvent(ctx context.Context, task domainsync.PlannedTask, existing domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	ref, fault, err := c.updateCalendarEventOnce(ctx, task, existing)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	if fault.ResponseClass == "Success" {
		return ref, nil
	}

	if fault.ResponseCode != "ErrorItemNotFound" {
		return domainsync.CalendarEventRef{}, formatItemResponseError(ref, fault)
	}

	refreshed, err := c.getCalendarEventRef(ctx, existing.EventID)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	ref, fault, err = c.updateCalendarEventOnce(ctx, task, refreshed)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	if fault.ResponseClass != "Success" {
		return domainsync.CalendarEventRef{}, formatItemResponseError(ref, fault)
	}

	return ref, nil
}

func (c *Client) doSOAP(ctx context.Context, body []byte) ([]byte, error) {
	payload := append([]byte(xml.Header), body...)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ews request failed with status %d: %s", resp.StatusCode, responseBody)
	}

	return responseBody, nil
}

type basicAuthTransport struct {
	username string
	password string
	domain   string
	base     http.RoundTripper
}

func (t *basicAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	if strings.TrimSpace(t.domain) != "" {
		clone.SetBasicAuth(t.domain+"\\"+t.username, t.password)
	} else {
		clone.SetBasicAuth(t.username, t.password)
	}
	return t.base.RoundTrip(clone)
}

type soapEnvelope struct {
	XMLName xml.Name `xml:"s:Envelope"`
	S       string   `xml:"xmlns:s,attr"`
	M       string   `xml:"xmlns:m,attr"`
	T       string   `xml:"xmlns:t,attr"`
	Body    any      `xml:"s:Body"`
}

type createItemBody struct {
	CreateItem createItemRequest `xml:"m:CreateItem"`
}

type createItemRequest struct {
	SendMeetingInvitations string            `xml:"SendMeetingInvitations,attr"`
	SavedItemFolderID      savedItemFolderID `xml:"m:SavedItemFolderId"`
	Items                  itemsNode         `xml:"m:Items"`
}

type savedItemFolderID struct {
	DistinguishedFolderID distinguishedFolderID `xml:"t:DistinguishedFolderId"`
}

type distinguishedFolderID struct {
	ID      string      `xml:"Id,attr"`
	Mailbox mailboxNode `xml:"t:Mailbox"`
}

type mailboxNode struct {
	EmailAddress string `xml:"t:EmailAddress"`
}

type itemsNode struct {
	CalendarItem calendarItemNode `xml:"t:CalendarItem"`
}

type calendarItemNode struct {
	Subject string    `xml:"t:Subject,omitempty"`
	Body    *bodyNode `xml:"t:Body,omitempty"`
	Start   string    `xml:"t:Start,omitempty"`
	End     string    `xml:"t:End,omitempty"`
}

type bodyNode struct {
	BodyType string `xml:"BodyType,attr"`
	Text     string `xml:",chardata"`
}

type getFolderBody struct {
	GetFolder getFolderRequest `xml:"m:GetFolder"`
}

type getItemBody struct {
	GetItem getItemRequest `xml:"m:GetItem"`
}

type getItemRequest struct {
	ItemShape itemShapeNode `xml:"m:ItemShape"`
	ItemIDs   itemIDsNode   `xml:"m:ItemIds"`
}

type itemShapeNode struct {
	BaseShape string `xml:"t:BaseShape"`
}

type getFolderRequest struct {
	FolderShape folderShapeNode `xml:"m:FolderShape"`
	FolderIDs   folderIDsNode   `xml:"m:FolderIds"`
}

type folderShapeNode struct {
	BaseShape string `xml:"t:BaseShape"`
}

type folderIDsNode struct {
	DistinguishedFolderID distinguishedFolderID `xml:"t:DistinguishedFolderId"`
}

type updateItemBody struct {
	UpdateItem updateItemRequest `xml:"m:UpdateItem"`
}

type updateItemRequest struct {
	MessageDisposition                    string          `xml:"MessageDisposition,attr"`
	ConflictResolution                    string          `xml:"ConflictResolution,attr"`
	SendMeetingInvitationsOrCancellations string          `xml:"SendMeetingInvitationsOrCancellations,attr"`
	ItemChanges                           itemChangesNode `xml:"m:ItemChanges"`
}

type itemChangesNode struct {
	ItemChange itemChangeNode `xml:"t:ItemChange"`
}

type itemChangeNode struct {
	ItemID  itemIDNode  `xml:"t:ItemId"`
	Updates updatesNode `xml:"t:Updates"`
}

type itemIDsNode struct {
	ItemID itemIDNode `xml:"t:ItemId"`
}

type itemIDNode struct {
	ID        string `xml:"Id,attr"`
	ChangeKey string `xml:"ChangeKey,attr,omitempty"`
}

type updatesNode struct {
	Fields []setItemField `xml:"t:SetItemField"`
}

type setItemField struct {
	FieldURI     fieldURINode     `xml:"t:FieldURI"`
	CalendarItem calendarItemNode `xml:"t:CalendarItem"`
}

type fieldURINode struct {
	FieldURI string `xml:"FieldURI,attr"`
}

func newGetFolderEnvelope(mailbox string) soapEnvelope {
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: getFolderBody{
			GetFolder: getFolderRequest{
				FolderShape: folderShapeNode{
					BaseShape: "Default",
				},
				FolderIDs: folderIDsNode{
					DistinguishedFolderID: distinguishedFolderID{
						ID: "calendar",
						Mailbox: mailboxNode{
							EmailAddress: mailbox,
						},
					},
				},
			},
		},
	}
}

func newGetItemEnvelope(eventID string) soapEnvelope {
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: getItemBody{
			GetItem: getItemRequest{
				ItemShape: itemShapeNode{
					BaseShape: "IdOnly",
				},
				ItemIDs: itemIDsNode{
					ItemID: itemIDNode{
						ID: eventID,
					},
				},
			},
		},
	}
}

func newCreateItemEnvelope(mailbox string, task domainsync.PlannedTask) soapEnvelope {
	startAt, endAt := eventWindow(task)
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: createItemBody{
			CreateItem: createItemRequest{
				SendMeetingInvitations: "SendToNone",
				SavedItemFolderID: savedItemFolderID{
					DistinguishedFolderID: distinguishedFolderID{
						ID: "calendar",
						Mailbox: mailboxNode{
							EmailAddress: mailbox,
						},
					},
				},
				Items: itemsNode{
					CalendarItem: calendarItemNode{
						Subject: task.Title,
						Body: &bodyNode{
							BodyType: "Text",
							Text:     task.Description,
						},
						Start: startAt.Format(time.RFC3339),
						End:   endAt.Format(time.RFC3339),
					},
				},
			},
		},
	}
}

func newUpdateItemEnvelope(task domainsync.PlannedTask, existing domainsync.CalendarEventRef) soapEnvelope {
	startAt, endAt := eventWindow(task)
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: updateItemBody{
			UpdateItem: updateItemRequest{
				MessageDisposition:                    "SaveOnly",
				ConflictResolution:                    "AlwaysOverwrite",
				SendMeetingInvitationsOrCancellations: "SendToNone",
				ItemChanges: itemChangesNode{
					ItemChange: itemChangeNode{
						ItemID: itemIDNode{
							ID:        existing.EventID,
							ChangeKey: existing.ChangeKey,
						},
						Updates: updatesNode{
							Fields: []setItemField{
								{
									FieldURI:     fieldURINode{FieldURI: "item:Subject"},
									CalendarItem: calendarItemNode{Subject: task.Title},
								},
								{
									FieldURI: fieldURINode{FieldURI: "item:Body"},
									CalendarItem: calendarItemNode{
										Body: &bodyNode{BodyType: "Text", Text: task.Description},
									},
								},
								{
									FieldURI:     fieldURINode{FieldURI: "calendar:Start"},
									CalendarItem: calendarItemNode{Start: startAt.Format(time.RFC3339)},
								},
								{
									FieldURI:     fieldURINode{FieldURI: "calendar:End"},
									CalendarItem: calendarItemNode{End: endAt.Format(time.RFC3339)},
								},
							},
						},
					},
				},
			},
		},
	}
}

func parseItemID(responseBody []byte) (domainsync.CalendarEventRef, error) {
	ref, fault, err := parseItemRef(responseBody)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	if err := formatItemResponseError(ref, fault); err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	return ref, nil
}

type upsertResponseFault struct {
	ResponseClass string
	ResponseCode  string
	MessageText   string
}

func parseUpsertResponse(responseBody []byte) (itemIDNode, upsertResponseFault, error) {
	decoder := xml.NewDecoder(bytes.NewReader(responseBody))

	var (
		itemID itemIDNode
		fault  upsertResponseFault
	)

	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return itemID, fault, nil
			}
			return itemIDNode{}, upsertResponseFault{}, err
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}

		switch start.Name.Local {
		case "CreateItemResponseMessage", "UpdateItemResponseMessage", "GetItemResponseMessage":
			for _, attr := range start.Attr {
				if attr.Name.Local == "ResponseClass" {
					fault.ResponseClass = strings.TrimSpace(attr.Value)
					break
				}
			}
		case "ResponseCode":
			var responseCode string
			if err := decoder.DecodeElement(&responseCode, &start); err != nil {
				return itemIDNode{}, upsertResponseFault{}, err
			}
			fault.ResponseCode = strings.TrimSpace(responseCode)
		case "MessageText":
			var messageText string
			if err := decoder.DecodeElement(&messageText, &start); err != nil {
				return itemIDNode{}, upsertResponseFault{}, err
			}
			fault.MessageText = strings.TrimSpace(messageText)
		case "ItemId":
			for _, attr := range start.Attr {
				switch attr.Name.Local {
				case "Id":
					itemID.ID = strings.TrimSpace(attr.Value)
				case "ChangeKey":
					itemID.ChangeKey = strings.TrimSpace(attr.Value)
				}
			}
		}
	}
}

func (c *Client) updateCalendarEventOnce(ctx context.Context, task domainsync.PlannedTask, existing domainsync.CalendarEventRef) (domainsync.CalendarEventRef, upsertResponseFault, error) {
	body, err := xml.MarshalIndent(newUpdateItemEnvelope(task, existing), "", "  ")
	if err != nil {
		return domainsync.CalendarEventRef{}, upsertResponseFault{}, err
	}

	responseBody, err := c.doSOAP(ctx, body)
	if err != nil {
		return domainsync.CalendarEventRef{}, upsertResponseFault{}, err
	}

	return parseItemRef(responseBody)
}

func (c *Client) getCalendarEventRef(ctx context.Context, eventID string) (domainsync.CalendarEventRef, error) {
	body, err := xml.MarshalIndent(newGetItemEnvelope(eventID), "", "  ")
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	responseBody, err := c.doSOAP(ctx, body)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	ref, fault, err := parseItemRef(responseBody)
	if err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	if err := formatItemResponseError(ref, fault); err != nil {
		return domainsync.CalendarEventRef{}, err
	}

	return ref, nil
}

func parseItemRef(responseBody []byte) (domainsync.CalendarEventRef, upsertResponseFault, error) {
	itemID, fault, err := parseUpsertResponse(responseBody)
	if err != nil {
		return domainsync.CalendarEventRef{}, upsertResponseFault{}, err
	}

	return domainsync.CalendarEventRef{
		EventID:   itemID.ID,
		ChangeKey: itemID.ChangeKey,
	}, fault, nil
}

func formatItemResponseError(ref domainsync.CalendarEventRef, fault upsertResponseFault) error {
	if strings.TrimSpace(fault.ResponseClass) != "" && fault.ResponseClass != "Success" {
		return fmt.Errorf(
			"ews response failed: ResponseClass=%s ResponseCode=%s MessageText=%s",
			fault.ResponseClass,
			strings.TrimSpace(fault.ResponseCode),
			strings.TrimSpace(fault.MessageText),
		)
	}

	if strings.TrimSpace(ref.EventID) == "" {
		if strings.TrimSpace(fault.ResponseClass) != "" || strings.TrimSpace(fault.ResponseCode) != "" || strings.TrimSpace(fault.MessageText) != "" {
			return fmt.Errorf(
				"ews response did not contain item id: ResponseClass=%s ResponseCode=%s MessageText=%s",
				strings.TrimSpace(fault.ResponseClass),
				strings.TrimSpace(fault.ResponseCode),
				strings.TrimSpace(fault.MessageText),
			)
		}

		return fmt.Errorf("ews response did not contain item id")
	}

	return nil
}

func eventWindow(task domainsync.PlannedTask) (time.Time, time.Time) {
	switch {
	case !task.StartAt.IsZero() && !task.DueAt.IsZero():
		return task.StartAt, task.DueAt
	case !task.StartAt.IsZero():
		return task.StartAt, task.StartAt.Add(time.Hour)
	case !task.DueAt.IsZero():
		return task.DueAt, task.DueAt.Add(time.Hour)
	default:
		now := time.Now().UTC()
		return now, now.Add(time.Hour)
	}
}
