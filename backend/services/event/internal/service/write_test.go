package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func TestCreateEventPreservesStoredFingerprint(t *testing.T) {
	key := "create-key"
	input := CreateInput{
		EventDraft:  domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20"},
		TagsPresent: true, IdempotencyKey: &key,
	}
	actor := domain.Actor{ID: viewerID, Roles: []string{"ADMIN"}}
	existing := domain.EventDetail{EventCard: domain.EventCard{ID: firstEvent, AuthorName: "Original organizer"}}
	events := New(createStore{find: func(_ context.Context, authorID, idempotencyKey string, fingerprint []byte) (domain.EventDetail, bool, error) {
		const previousPayload = `{"Title":"Meetup","Description":"Description","Date":"2027-01-20","TagsPresent":true}`
		previous := sha256.Sum256([]byte(previousPayload))
		if idempotencyKey != key || !bytes.Equal(fingerprint, previous[:]) || authorID != actor.ID {
			t.Fatalf("unexpected saved result lookup for %s / %s / %x", authorID, idempotencyKey, fingerprint)
		}
		return existing, true, nil
	}}, nil, nil)
	result, err := events.CreateEvent(t.Context(), actor, input, nil)
	if err != nil || result != existing {
		t.Fatalf("got %+v, %v, want stored event %+v", result, err, existing)
	}
}

type createStore struct {
	Repository
	find func(context.Context, string, string, []byte) (domain.EventDetail, bool, error)
}

func (s createStore) FindCreateResult(ctx context.Context, authorID, key string, payloadHash []byte) (domain.EventDetail, bool, error) {
	return s.find(ctx, authorID, key, payloadHash)
}
