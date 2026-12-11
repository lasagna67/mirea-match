package app

import (
	"context"
	"errors"
	"strings"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
)

type profileNames struct {
	client profilev1.ProfileServiceClient
}

func (p profileNames) organizerName(ctx context.Context, userID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	response, err := p.client.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{UserId: userID})
	if err != nil {
		return "", err
	}
	account := response.GetProfile()
	if !strings.EqualFold(account.GetUserId(), userID) {
		return "", errors.New("Profile returned data for a different account")
	}
	return strings.TrimSpace(strings.TrimSpace(account.GetFirstName()) + " " + strings.TrimSpace(account.GetLastName())), nil
}
