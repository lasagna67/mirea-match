package kafka

import (
	"encoding/json"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/twmb/franz-go/pkg/kgo"
)

func decodeEvent(record *kgo.Record) (domain.IncomingEvent, bool) {
	var event domain.EventCreation
	if json.Unmarshal(record.Value, &event) != nil || !event.Valid() || !strings.EqualFold(string(record.Key), event.EventID) {
		return domain.IncomingEvent{}, false
	}
	return domain.IncomingEvent{SourceEventID: event.EventID, Type: event.Type, Payload: record.Value}, true
}
