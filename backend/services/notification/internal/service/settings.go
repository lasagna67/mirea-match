package service

import (
	"context"
	"fmt"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func (s *Service) ListNotificationSettings(ctx context.Context, userID string) ([]NotificationSetting, error) {
	if !domain.ValidID(userID) {
		return nil, domain.ValidationError{Field: "userId"}
	}
	preferences, err := s.repo.ListCategoryPreferences(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list notification settings: %w", err)
	}

	items := make([]NotificationSetting, 0, len(preferences))
	for _, preference := range preferences {
		items = append(items, effectiveSetting(preference))
	}
	return items, nil
}

func (s *Service) SetNotificationEnabled(ctx context.Context, setting domain.CategorySetting) (NotificationSetting, error) {
	if err := setting.Validate(); err != nil {
		return NotificationSetting{}, err
	}
	preference, err := s.repo.SetCategoryPreference(ctx, setting)
	if err != nil {
		return NotificationSetting{}, fmt.Errorf("set notification setting: %w", err)
	}
	return effectiveSetting(preference), nil
}

func effectiveSetting(preference CategoryPreference) NotificationSetting {
	category := preference.Category
	category.DefaultEnabled = defaultCategoryEnabled(category.Code)
	enabled := category.DefaultEnabled
	if preference.EnabledOverride != nil {
		enabled = *preference.EnabledOverride
	}
	return NotificationSetting{Category: category, Enabled: enabled}
}

func defaultCategoryEnabled(code string) bool {
	switch code {
	case "new_match", "new_message", "new_like", "match_cancelled":
		return true
	default:
		return false
	}
}
