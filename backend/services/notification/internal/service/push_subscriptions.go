package service

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (s *Service) UpsertPushSubscription(ctx context.Context, subscription domain.PushSubscription) (string, error) {
	if err := subscription.Validate(); err != nil {
		return "", err
	}
	id, err := s.repo.UpsertPushSubscription(ctx, subscription)
	if err != nil {
		return "", fmt.Errorf("save push subscription: %w", err)
	}
	return id, nil
}

func (s *Service) DeletePushSubscription(ctx context.Context, userID, subscriptionID string) error {
	if !domain.ValidID(userID) {
		return domain.ValidationError{Field: "userId"}
	}
	if !domain.ValidID(subscriptionID) {
		return domain.ValidationError{Field: "subscriptionId"}
	}
	if err := s.repo.DeletePushSubscription(ctx, userID, subscriptionID); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}
