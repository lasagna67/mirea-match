package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"reflect"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

func TestCreateEventPreservesStoredFingerprint(t *testing.T) {
	key := "create-key"
	input := CreateInput{
		EventDraft:     domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20", TagIDs: []string{}},
		IdempotencyKey: &key,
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
	}}, nil)
	result, err := events.CreateEvent(t.Context(), actor, input)
	if err != nil || !reflect.DeepEqual(result, existing) {
		t.Fatalf("got %+v, %v, want stored event %+v", result, err, existing)
	}
}

func TestCreateEventRejectsInvalidKeyBeforeLookup(t *testing.T) {
	key := "  "
	input := CreateInput{
		EventDraft:     domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20"},
		IdempotencyKey: &key,
	}
	actor := domain.Actor{ID: viewerID, Roles: []string{"TEACHER"}}
	_, err := New(createStore{}, nil).CreateEvent(t.Context(), actor, input)
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("invalid key: %v", err)
	}
}

func TestCreateEventConflictBeforeProfileLookup(t *testing.T) {
	key := "same-key"
	input := CreateInput{
		EventDraft:     domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20"},
		IdempotencyKey: &key,
	}
	actor := domain.Actor{ID: viewerID, Roles: []string{"TEACHER"}}
	events := New(createStore{find: func(_ context.Context, _, _ string, hash []byte) (domain.EventDetail, bool, error) {
		want := sha256.Sum256([]byte(`{"Title":"Meetup","Description":"Description","Date":"2027-01-20","TagsPresent":false}`))
		if !bytes.Equal(hash, want[:]) {
			t.Fatalf("unexpected hash for omitted tags: %x", hash)
		}
		return domain.EventDetail{}, false, domain.ErrIdempotencyConflict
	}}, nil)
	if _, err := events.CreateEvent(t.Context(), actor, input); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("key conflict: %v", err)
	}
}

func TestCreateEventRequiresProfilesForNewEvent(t *testing.T) {
	actor := domain.Actor{ID: viewerID, Roles: []string{"TEACHER"}}
	input := CreateInput{EventDraft: domain.EventDraft{Title: "Meetup", Description: "Description", Date: "2027-01-20"}}
	_, err := New(createStore{}, nil).CreateEvent(t.Context(), actor, input)
	if !errors.Is(err, ErrProfilesUnavailable) {
		t.Fatalf("missing profile provider: %v", err)
	}
}

type createStore struct {
	Repository
	find func(context.Context, string, string, []byte) (domain.EventDetail, bool, error)
}

func (s createStore) FindCreateResult(ctx context.Context, authorID, key string, payloadHash []byte) (domain.EventDetail, bool, error) {
	return s.find(ctx, authorID, key, payloadHash)
}
