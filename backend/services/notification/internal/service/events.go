package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (s *Service) EventCreated(ctx context.Context, job domain.InboxJob) (domain.DispatchBatch, error) {
	var event domain.EventCreation
	if json.Unmarshal(job.Payload, &event) != nil || !event.Valid() || !strings.EqualFold(event.EventID, job.SourceEventID) {
		return domain.DispatchBatch{}, domain.ValidationError{Field: "payload"}
	}
	const pageSize = 500
	ids, err := s.repo.ListEventSubscribers(ctx, job.Cursor, pageSize+1)
	if err != nil {
		return domain.DispatchBatch{}, err
	}
	batch := domain.DispatchBatch{
		CategoryCode: "new_event", Title: "Новое мероприятие", Content: &event.Title,
		Payload: domain.NotificationContext{EventID: &event.EventID},
	}
	if len(ids) > pageSize {
		ids = ids[:pageSize]
		batch.NextCursor = ids[pageSize-1]
	}
	batch.ReceiverIDs = ids
	return batch, nil
}
