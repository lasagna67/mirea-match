package kafka

import (
	"encoding/json"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/twmb/franz-go/pkg/kgo"
)

// The matches topic carries confirmed pairs without a type discriminator.
func decodeMatch(record *kgo.Record) (domain.IncomingEvent, bool) {
	var m domain.MatchEvent
	if json.Unmarshal(record.Value, &m) != nil || !m.Valid() {
		return domain.IncomingEvent{}, false
	}
	return domain.IncomingEvent{SourceEventID: m.MatchID, Type: domain.MatchConfirmed, Payload: record.Value}, true
}
