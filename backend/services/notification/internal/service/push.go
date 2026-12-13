package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

type PushStore interface {
	ClaimPushDelivery(context.Context) (domain.PushDelivery, bool, error)
	LoadPushTarget(context.Context, domain.PushDelivery) (domain.PushTarget, error)
	SaveDeliveryResult(context.Context, domain.PushDelivery, domain.DeliveryResult) error
	ExpireSubscription(context.Context, domain.PushDelivery, domain.PushSubscription) error
}

type PushSender interface {
	Send(context.Context, domain.PushSubscription, domain.PushMessage) (int, time.Duration, error)
}

type PushWorker struct {
	store  PushStore
	sender PushSender
	log    *slog.Logger
}

func NewPushWorker(store PushStore, sender PushSender, log *slog.Logger) *PushWorker {
	return &PushWorker{store: store, sender: sender, log: log}
}

func (w *PushWorker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		work, cancel := context.WithTimeout(ctx, 25*time.Second)
		found, err := w.ProcessNext(work)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			w.log.ErrorContext(ctx, "process push delivery", "error", err)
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

func (w *PushWorker) ProcessNext(ctx context.Context) (bool, error) {
	task, found, err := w.store.ClaimPushDelivery(ctx)
	if err != nil || !found {
		return false, err
	}
	if time.Since(task.CreatedAt) >= time.Hour {
		return true, w.store.SaveDeliveryResult(ctx, task, domain.DeliveryResult{Status: domain.DeliveryCancelled})
	}
	target, err := w.store.LoadPushTarget(ctx, task)
	if err != nil {
		return true, err
	}
	enabled := defaultCategoryEnabled(target.Message.CategoryCode)
	if target.EnabledOverride != nil {
		enabled = *target.EnabledOverride
	}
	if !enabled {
		return true, w.store.SaveDeliveryResult(ctx, task, domain.DeliveryResult{Status: domain.DeliveryCancelled})
	}
	code, delay, err := w.sender.Send(ctx, target.Subscription, target.Message)
	if ctx.Err() != nil {
		return true, ctx.Err()
	}
	if code == 404 || code == 410 {
		return true, w.store.ExpireSubscription(ctx, task, target.Subscription)
	}
	result := domain.DeliveryResult{Status: domain.DeliveryFailed}
	switch {
	case err == nil && code >= 200 && code < 300:
		result.Status = domain.DeliverySent
	case task.Attempt < 8 && !errors.Is(err, domain.ErrInvalidPush) && (err != nil || code == 408 || code == 429 || code >= 500):
		result.Status = domain.DeliveryPending
		result.RetryAfter = max(delay, 5*time.Second<<(task.Attempt-1))
	}
	if result.Status != domain.DeliverySent {
		w.log.WarnContext(ctx, "push not accepted", "delivery_id", task.ID, "status", code, "attempt", task.Attempt, "result", result.Status)
	}
	return true, w.store.SaveDeliveryResult(ctx, task, result)
}
