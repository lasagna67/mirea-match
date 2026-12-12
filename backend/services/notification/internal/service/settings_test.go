package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
)

func TestListNotificationSettingsAppliesDefaultsAndOverrides(t *testing.T) {
	disabled, enabled := false, true
	notifications := New(notificationRepoStub{listPreferences: func(_ context.Context, gotUserID string) ([]CategoryPreference, error) {
		if gotUserID != userID {
			t.Fatalf("repository received %q, want %q", gotUserID, userID)
		}
		return []CategoryPreference{
			{Category: domain.Category{Code: "new_match", Title: "Новые мэтчи"}},
			{Category: domain.Category{Code: "new_message", Title: "Новые сообщения"}, EnabledOverride: &disabled},
			{Category: domain.Category{Code: "another_category"}, EnabledOverride: &enabled},
		}, nil
	}})
	got, err := notifications.ListNotificationSettings(t.Context(), userID)
	want := []NotificationSetting{
		{Category: domain.Category{Code: "new_match", Title: "Новые мэтчи", DefaultEnabled: true}, Enabled: true},
		{Category: domain.Category{Code: "new_message", Title: "Новые сообщения", DefaultEnabled: true}, Enabled: false},
		{Category: domain.Category{Code: "another_category"}, Enabled: true},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("settings = %+v, error = %v, want %+v", got, err, want)
	}
}

func TestListNotificationSettingsRejectsInvalidUser(t *testing.T) {
	notifications := New(notificationRepoStub{listPreferences: func(context.Context, string) ([]CategoryPreference, error) {
		t.Fatal("invalid user ID reached the repository")
		return nil, nil
	}})
	_, err := notifications.ListNotificationSettings(t.Context(), "bad-id")
	var invalid domain.ValidationError
	if !errors.As(err, &invalid) || invalid.Field != "userId" {
		t.Fatalf("error = %v, want invalid userId", err)
	}
}

func TestSetNotificationEnabled(t *testing.T) {
	input := domain.CategorySetting{UserID: userID, CategoryCode: "new_message", Enabled: false}
	for _, tt := range []struct {
		name string
		err  error
	}{
		{"saved explicit false", nil},
		{"unknown category", domain.ErrCategoryNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			notifications := New(notificationRepoStub{setPreference: func(_ context.Context, setting domain.CategorySetting) (CategoryPreference, error) {
				if setting != input {
					t.Fatalf("repository setting = %+v, want %+v", setting, input)
				}
				return CategoryPreference{
					Category:        domain.Category{Code: setting.CategoryCode, Title: "Новые сообщения"},
					EnabledOverride: &setting.Enabled,
				}, tt.err
			}})
			got, err := notifications.SetNotificationEnabled(t.Context(), input)
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}
			if tt.err == nil && (got.Enabled || !got.DefaultEnabled || got.Code != input.CategoryCode) {
				t.Fatalf("unexpected effective setting: %+v", got)
			}
		})
	}
}

func TestSetNotificationEnabledRejectsInvalidCategory(t *testing.T) {
	notifications := New(notificationRepoStub{setPreference: func(context.Context, domain.CategorySetting) (CategoryPreference, error) {
		t.Fatal("invalid category reached the repository")
		return CategoryPreference{}, nil
	}})
	_, err := notifications.SetNotificationEnabled(t.Context(), domain.CategorySetting{UserID: userID, CategoryCode: "-invalid"})
	var invalid domain.ValidationError
	if !errors.As(err, &invalid) || invalid.Field != "categoryCode" {
		t.Fatalf("error = %v, want invalid categoryCode", err)
	}
}
