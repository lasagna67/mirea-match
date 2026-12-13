package repo

import (
	"errors"
	"slices"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

func TestProfileCatalogReferencesPostgres(t *testing.T) {
	db := newProfileTestDB(t)
	for _, file := range []string{
		"20261210000000_create_profile_tables.sql",
		"20261213000000_add_profile_contacts.sql",
		"20261213001000_add_tag_type.sql",
		"20261213006000_create_profile_photos.sql",
	} {
		applyProfileTestMigration(t, db, file)
	}
	ctx := t.Context()
	const (
		owner      = "d48b72dd-f191-4d2a-abb8-13213955e996"
		tag        = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92"
		otherTag   = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93"
		eventTag   = "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94"
		eventID    = "692eb923-518b-4b6a-9c44-71ac6727497e"
		goal       = "78823658-a9dd-4f75-b38a-a4309ec0116a"
		unknown    = "16d9d59d-b262-4aaa-8256-012f477cf109"
		initialBio = "original bio"
	)
	const seed = `
		WITH profile AS (
			INSERT INTO profiles (user_id, first_name, last_name, description)
			VALUES ($1, 'Anna', 'Petrova', $2) RETURNING id
		), tags AS (
			INSERT INTO tags (id, title, type, event_id)
			VALUES ($3, 'First', 'INTEREST', NULL), ($4, 'Second', 'SKILL', NULL), ($6, 'Third', 'SKILL', $7)
			RETURNING id
		), goal AS (
			INSERT INTO goals (id, title) VALUES ($5, 'Goal') RETURNING id
		), tag_link AS (
			INSERT INTO profile_tags (profile_id, tag_id)
			SELECT profile.id, tags.id FROM profile, tags WHERE tags.id = $3
		)
		INSERT INTO profile_goals (profile_id, goal_id)
		SELECT profile.id, goal.id FROM profile, goal`
	if _, err := db.Pool().Exec(ctx, seed, owner, initialBio, tag, otherTag, goal, eventTag, eventID); err != nil {
		t.Fatal(err)
	}
	store := NewRepository(db)

	_, _, err := store.ReplaceProfile(ctx, owner, dto.Changes{
		Bio: new("updated bio"), TagIDs: new([]string{unknown}), GoalIDs: new([]string{goal}),
	})
	if !errors.Is(err, profileerrors.ErrUnknownProfileTag) {
		t.Fatalf("replace with missing tag: %v", err)
	}
	_, err = store.UpdateProfile(ctx, owner, dto.Changes{
		Bio: new("updated bio"), TagIDs: new([]string{otherTag}), GoalIDs: new([]string{unknown}),
	})
	if !errors.Is(err, profileerrors.ErrUnknownProfileGoal) {
		t.Fatalf("update with missing goal: %v", err)
	}
	profile, err := store.GetProfile(ctx, owner)
	if err != nil || profile.Description == nil || *profile.Description != initialBio ||
		!slices.Equal(profile.TagIDs, []string{tag}) || !slices.Equal(profile.GoalIDs, []string{goal}) {
		t.Fatalf("profile after failed writes: %+v, %v", profile, err)
	}
	t.Run("event tags are excluded from global types", func(t *testing.T) {
		for _, tt := range []struct {
			ids   []string
			types []dto.TagType
		}{
			{[]string{eventTag, tag}, []dto.TagType{dto.TagInterest}},
			{[]string{otherTag, tag, eventTag}, []dto.TagType{dto.TagInterest, dto.TagSkill}},
		} {
			profile, err := store.UpdateProfile(t.Context(), owner, dto.Changes{TagIDs: &tt.ids})
			if err != nil || !slices.Equal(profile.TagIDs, tt.ids) || !slices.Equal(profile.GlobalTagTypes, tt.types) {
				t.Fatalf("read global tag types: %+v, %v", profile, err)
			}
		}
	})
}
