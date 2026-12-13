package service

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
)

// Keep JSON field names and order stable to match hashes already stored in PostgreSQL.
func createFingerprint(draft domain.EventDraft) ([]byte, error) {
	payload, err := json.Marshal(struct {
		Title, Description, Date string
		TagsPresent              bool
		TagIDs                   []string `json:",omitempty"`
	}{
		Title:       draft.Title,
		Description: draft.Description,
		Date:        draft.Date,
		TagIDs:      draft.TagIDs, TagsPresent: draft.TagIDs != nil,
	})
	if err != nil {
		return nil, fmt.Errorf("encode event creation payload: %w", err)
	}
	hash := sha256.Sum256(payload)
	return hash[:], nil
}
