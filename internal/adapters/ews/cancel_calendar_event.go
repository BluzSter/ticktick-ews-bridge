package ews

import (
	"context"
	"encoding/xml"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type deleteItemBody struct {
	DeleteItem deleteItemRequest `xml:"m:DeleteItem"`
}

type deleteItemRequest struct {
	DeleteType               string        `xml:"DeleteType,attr"`
	SendMeetingCancellations string        `xml:"SendMeetingCancellations,attr"`
	ItemIDs                  deleteItemIDs `xml:"m:ItemIds"`
}

type deleteItemIDs struct {
	ItemID itemIDNode `xml:"t:ItemId"`
}

func (c *Client) CancelCalendarEvent(ctx context.Context, event domainsync.CalendarEventRef) error {
	body, err := xml.MarshalIndent(newDeleteItemEnvelope(event), "", "  ")
	if err != nil {
		return err
	}

	_, err = c.doSOAP(ctx, body)
	return err
}

func newDeleteItemEnvelope(event domainsync.CalendarEventRef) soapEnvelope {
	return soapEnvelope{
		S: "http://schemas.xmlsoap.org/soap/envelope/",
		M: "http://schemas.microsoft.com/exchange/services/2006/messages",
		T: "http://schemas.microsoft.com/exchange/services/2006/types",
		Body: deleteItemBody{
			DeleteItem: deleteItemRequest{
				DeleteType:               "MoveToDeletedItems",
				SendMeetingCancellations: "SendToNone",
				ItemIDs: deleteItemIDs{
					ItemID: itemIDNode{
						ID:        event.EventID,
						ChangeKey: event.ChangeKey,
					},
				},
			},
		},
	}
}
