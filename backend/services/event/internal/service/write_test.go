package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func TestCreateEventPreservesStoredFingerprint(t *testing.T) {
	key := "create-key"
	input := CreateInput{
		EventDraft:  domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20"},
		TagsPresent: true, IdempotencyKey: &key,
	}
	actor := domain.Actor{ID: viewerID, Roles: []string{"ADMIN"}, Name: strings.Repeat("a", 162)}
	existing := domain.EventDetail{EventCard: domain.EventCard{ID: firstEvent, AuthorName: "Original organizer"}}
	events := New(createStore{create: func(_ context.Context, params CreateParams) (domain.EventDetail, error) {
		const previousPayload = `{"Title":"Meetup","Description":"Description","Date":"2027-01-20","TagsPresent":true}`
		previous := sha256.Sum256([]byte(previousPayload))
		if params.IdempotencyKey == nil || *params.IdempotencyKey != key ||
			!bytes.Equal(params.PayloadHash, previous[:]) || params.AuthorID != actor.ID || params.AuthorName != "" {
			t.Fatalf("unexpected create parameters: %+v", params)
		}
		return existing, nil
	}}, nil)
	result, err := events.CreateEvent(t.Context(), actor, input, nil)
	if err != nil || result != existing {
		t.Fatalf("got %+v, %v, want stored event %+v", result, err, existing)
	}
}

type createStore struct {
	Repository
	create func(context.Context, CreateParams) (domain.EventDetail, error)
}

func (s createStore) CreateEvent(ctx context.Context, params CreateParams) (domain.EventDetail, error) {
	return s.create(ctx, params)
}
