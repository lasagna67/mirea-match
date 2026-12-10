package service

import (
	"context"
	"errors"
	"testing"
)

const (
	viewerID    = "d48b72dd-f191-4d2a-abb8-13213955e996"
	firstEvent  = "692eb923-518b-4b6a-9c44-71ac6727497e"
	secondEvent = "792eb923-518b-4b6a-9c44-71ac6727497e"
)

func TestListEventsCursor(t *testing.T) {
	first := EventCard{ID: firstEvent, Date: "2027-01-20"}
	second := EventCard{ID: secondEvent, Date: first.Date}
	var lastQuery ListQuery
	list := NewEventService(eventReaderStub{list: func(_ context.Context, query ListQuery) ([]EventCard, error) {
		lastQuery = query
		if query.After.EventID == "" {
			return []EventCard{first, second}, nil
		}
		return []EventCard{second}, nil
	}}, nil)
	req := ListRequest{UserID: viewerID, Relation: RelationJoined, Limit: 1}
	page, err := list.ListEvents(t.Context(), req)
	if err != nil || len(page.Items) != 1 || page.Items[0] != first || page.NextCursor == nil {
		t.Fatalf("first page = %+v, error = %v", page, err)
	}
	if lastQuery.Limit != 2 || lastQuery.Relation != RelationJoined || lastQuery.UserID != viewerID {
		t.Fatalf("unexpected query: %+v", lastQuery)
	}
	req.Cursor = *page.NextCursor
	page, err = list.ListEvents(t.Context(), req)
	if err != nil || len(page.Items) != 1 || page.Items[0] != second || page.NextCursor != nil {
		t.Fatalf("last page = %+v, error = %v", page, err)
	}
	if lastQuery.After != (Position{Date: first.Date, EventID: first.ID}) {
		t.Fatalf("unexpected cursor position: %+v", lastQuery.After)
	}
}

func TestListEventsRejectsInvalidInput(t *testing.T) {
	list := NewEventService(eventReaderStub{list: func(context.Context, ListQuery) ([]EventCard, error) {
		t.Fatal("invalid request reached the repository")
		return nil, nil
	}}, nil)
	for _, tt := range []struct {
		name string
		req  ListRequest
		want error
	}{
		{"missing identity", ListRequest{}, ErrIdentityRequired},
		{"unknown relation", ListRequest{UserID: viewerID, Relation: "saved"}, ErrInvalidQuery},
		{"unknown cursor", ListRequest{UserID: viewerID, Cursor: "invalid"}, ErrInvalidQuery},
		{"same range bounds", ListRequest{UserID: viewerID, DateFrom: "2027-01-20", DateTo: "2027-01-20"}, ErrInvalidQuery},
		{"invalid date", ListRequest{UserID: viewerID, DateFrom: "2027-02-29"}, ErrInvalidQuery},
		{"invalid limit", ListRequest{UserID: viewerID, Limit: 101}, ErrInvalidQuery},
		{"tags disabled", ListRequest{UserID: viewerID, TagIDs: []string{firstEvent}}, ErrTagsUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := list.ListEvents(t.Context(), tt.req); !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

type eventReaderStub struct {
	EventStore
	list func(context.Context, ListQuery) ([]EventCard, error)
	get  func(context.Context, string, string) (EventDetail, error)
}

func (s eventReaderStub) ListEvents(ctx context.Context, query ListQuery) ([]EventCard, error) {
	return s.list(ctx, query)
}

func (s eventReaderStub) GetEvent(ctx context.Context, userID, eventID string) (EventDetail, error) {
	return s.get(ctx, userID, eventID)
}
