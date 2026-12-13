package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (s *Service) MatchConfirmed(_ context.Context, job domain.InboxJob) (domain.DispatchBatch, error) {
	var m domain.MatchEvent
	if json.Unmarshal(job.Payload, &m) != nil || !m.Valid() || !strings.EqualFold(m.MatchID, job.SourceEventID) {
		return domain.DispatchBatch{}, domain.ValidationError{Field: "payload"}
	}
	return domain.DispatchBatch{
		ReceiverIDs:  []string{m.FirstUserID, m.SecondUserID},
		CategoryCode: "new_match", Title: "У вас новый мэтч",
		Payload: domain.NotificationContext{MatchID: &m.MatchID},
	}, nil
}
