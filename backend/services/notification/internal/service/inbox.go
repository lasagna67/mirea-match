package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

const maxPageAttempts = 8

type InboxHandler func(context.Context, domain.InboxJob) (domain.DispatchBatch, error)

func (s *Service) Enqueue(ctx context.Context, event domain.IncomingEvent) (bool, error) {
	if err := event.Validate(); err != nil {
		return false, err
	}
	return s.repo.Enqueue(ctx, event)
}

func (w *InboxWorker) Dispatch(ctx context.Context, job domain.InboxJob, batch domain.DispatchBatch) error {
	if err := batch.Validate(); err != nil {
		return err
	}
	if batch.NextCursor != "" && batch.NextCursor == job.Cursor {
		return domain.ValidationError{Field: "nextCursor"}
	}
	return w.store.SaveDispatch(ctx, job, batch, defaultCategoryEnabled(batch.CategoryCode))
}

type InboxWorker struct {
	store    InboxRepository
	log      *slog.Logger
	handlers map[string]InboxHandler
	types    []string
}

func NewInboxWorker(store InboxRepository, handlers map[string]InboxHandler, log *slog.Logger) *InboxWorker {
	w := &InboxWorker{store: store, log: log, handlers: handlers}
	for name, handler := range handlers {
		if handler != nil {
			w.types = append(w.types, name)
		}
	}
	return w
}

// Each attempt covers a single page, so large broadcasts can yield to other jobs.
func (w *InboxWorker) ProcessNext(ctx context.Context) (bool, error) {
	job, found, err := w.store.ClaimInbox(ctx, w.types)
	if err != nil || !found {
		return false, err
	}
	pageCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if job.Attempts > maxPageAttempts {
		return true, w.store.RetryInbox(ctx, job, 0, true)
	}
	batch, err := w.handlers[job.Type](pageCtx, job)
	if err == nil {
		err = w.Dispatch(pageCtx, job, batch)
	}
	if err == nil || errors.Is(err, domain.ErrLeaseLost) || ctx.Err() != nil {
		return true, err
	}
	delay := time.Second << (job.Attempts - 1)
	retryErr := w.store.RetryInbox(ctx, job, delay, job.Attempts >= maxPageAttempts)
	return true, fmt.Errorf("inbox %s attempt %d: %w", job.ID, job.Attempts, errors.Join(err, retryErr))
}

func (w *InboxWorker) Run(ctx context.Context) {
	if len(w.types) == 0 {
		return
	}
	for ctx.Err() == nil {
		workCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		found, err := w.ProcessNext(workCtx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			w.log.ErrorContext(ctx, "process notification inbox", "error", err)
		}
		if found && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
