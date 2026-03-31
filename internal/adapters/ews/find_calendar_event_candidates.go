package ews

import (
	"context"
	"encoding/xml"
	"io"
	"strings"
	"time"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type findItemBody struct {
	FindItem findItemRequest `xml:"m:FindItem"`
}

type findItemRequest struct {
	Traversal       string             `xml:"Traversal,attr"`
	ItemShape       findItemShapeNode  `xml:"m:ItemShape"`
	CalendarView    calendarViewNode   `xml:"m:CalendarView"`
	ParentFolderIDs folderIDsNode      `xml:"m:ParentFolderIds"`
}

type findItemShapeNode struct {
	BaseShape string `xml:"t:BaseShape"`
}

type calendarViewNode struct {
	MaxEntriesReturned int    `xml:"MaxEntriesReturned,attr"`
	StartDate          string `xml:"StartDate,attr"`
	EndDate            string `xml:"EndDate,attr"`
}

type findCalendarItemNode struct {
	ItemID  itemIDNode `xml:"ItemId"`
	Subject string     `xml:"Subject"`
	Body    bodyNode   `xml:"Body"`
	Start   string     `xml:"Start"`
	End     string     `xml:"End"`
}

func (c *Client) FindCalendarEventCandidates(ctx context.Context, windowStart time.Time, windowEnd time.Time) ([]domainsync.CalendarEventCandidate, error) {
	body, err := xml.MarshalIndent(newFindItemEnvelope(c.mailbox, windowStart, windowEnd), "", "  ")
	if err != nil {
		return nil, err
	}

	responseBody, err := c.doSOAP(ctx, body)
	if err != nil {
		return nil, err
	}

	return parseCalendarEventCandidates(responseBody)
}

func newFindItemEnvelope(mailbox string, windowStart time.Time, windowEnd time.Time) soapEnvelope {
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: findItemBody{
			FindItem: findItemRequest{
				Traversal: "Shallow",
				ItemShape: findItemShapeNode{
					BaseShape: "AllProperties",
				},
				CalendarView: calendarViewNode{
					MaxEntriesReturned: 20,
					StartDate:          windowStart.Format(time.RFC3339),
					EndDate:            windowEnd.Format(time.RFC3339),
				},
				ParentFolderIDs: folderIDsNode{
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

func parseCalendarEventCandidates(responseBody []byte) ([]domainsync.CalendarEventCandidate, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(responseBody)))

	var candidates []domainsync.CalendarEventCandidate
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return candidates, nil
			}
			return nil, err
		}

		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "CalendarItem" {
			continue
		}

		var node findCalendarItemNode
		if err := decoder.DecodeElement(&node, &start); err != nil {
			return nil, err
		}

		candidate, err := mapCalendarItemNode(node)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, candidate)
	}
}

func mapCalendarItemNode(node findCalendarItemNode) (domainsync.CalendarEventCandidate, error) {
	candidate := domainsync.CalendarEventCandidate{
		EventID:     strings.TrimSpace(node.ItemID.ID),
		ChangeKey:   strings.TrimSpace(node.ItemID.ChangeKey),
		Title:       strings.TrimSpace(node.Subject),
		Description: strings.TrimSpace(node.Body.Text),
	}

	var err error
	if strings.TrimSpace(node.Start) != "" {
		candidate.StartAt, err = time.Parse(time.RFC3339, strings.TrimSpace(node.Start))
		if err != nil {
			return domainsync.CalendarEventCandidate{}, err
		}
	}

	if strings.TrimSpace(node.End) != "" {
		candidate.DueAt, err = time.Parse(time.RFC3339, strings.TrimSpace(node.End))
		if err != nil {
			return domainsync.CalendarEventCandidate{}, err
		}
	}

	return candidate, nil
}
