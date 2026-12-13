package service

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (s *Service) MarkNotificationRead(ctx context.Context, userID, notificationID string) error {
	if !domain.ValidID(userID) {
		return domain.ValidationError{Field: "userId"}
	}
	if !domain.ValidID(notificationID) {
		return domain.ValidationError{Field: "notificationId"}
	}
	if err := s.repo.MarkNotificationRead(ctx, userID, notificationID); err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	return nil
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context, userID string) error {
	if !domain.ValidID(userID) {
		return domain.ValidationError{Field: "userId"}
	}
	if err := s.repo.MarkAllNotificationsRead(ctx, userID); err != nil {
		return fmt.Errorf("mark all notifications read: %w", err)
	}
	return nil
}
