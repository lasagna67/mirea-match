package app

import (
	"context"
	"fmt"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	"strings"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
)

const profileTimeout = 2 * time.Second

type profileClient struct {
	client profilev1.ProfileServiceClient
}

// Walk the existing catalog once and preserve the requested order.
func (p profileClient) ValidateTags(ctx context.Context, userID, eventID string, ids []string) error {
	_, err := p.ResolveTags(ctx, userID, eventID, ids)
	return err
}

func (p profileClient) ResolveTags(ctx context.Context, userID, eventID string, ids []string) ([]domain.Tag, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, profileTimeout)
	defer cancel()
	missing := make(map[string]bool, len(ids))
	found := make(map[string]domain.Tag, len(ids))
	for _, id := range ids {
		missing[strings.ToLower(id)] = true
	}
	req := &profilev1.ListCatalogRequest{UserId: userID, Kind: profilev1.CatalogKind_CATALOG_KIND_TAGS, Limit: 100}
	if eventID != "" {
		req.EventId = &eventID
	}
	for {
		page, err := p.client.ListCatalog(ctx, req)
		if err != nil {
			return nil, profileLookupError(ctx, err)
		}
		if page == nil {
			return nil, service.ErrInvalidProfileResponse
		}
		for _, item := range page.GetItems() {
			key := strings.ToLower(item.GetId())
			if missing[key] {
				found[key] = domain.Tag{ID: item.GetId(), Title: item.GetTitle(), Scope: item.GetScope(), EventID: item.EventId, Origin: item.GetOrigin()}
				delete(missing, key)
			}
		}
		if len(missing) == 0 {
			tags := make([]domain.Tag, 0, len(ids))
			for _, id := range ids {
				tags = append(tags, found[strings.ToLower(id)])
			}
			return tags, nil
		}
		if page.GetNextCursor() == "" {
			return nil, domain.ValidationError{Field: "tagIds"}
		}
		if page.GetNextCursor() == req.Cursor {
			return nil, service.ErrInvalidProfileResponse
		}
		req.Cursor = page.GetNextCursor()
	}
}

func (p profileClient) OrganizerName(ctx context.Context, userID string) (string, error) {
	rpcCtx, cancel := context.WithTimeout(ctx, profileTimeout)
	defer cancel()
	response, err := p.client.GetOwnProfile(rpcCtx, &profilev1.GetOwnProfileRequest{UserId: userID})
	if err != nil {
		return "", profileLookupError(ctx, err)
	}
	account := response.GetProfile()
	if account == nil || !strings.EqualFold(account.GetUserId(), userID) {
		return "", fmt.Errorf("%w: missing or mismatched organizer", service.ErrInvalidProfileResponse)
	}
	return strings.TrimSpace(strings.TrimSpace(account.GetFirstName()) + " " + strings.TrimSpace(account.GetLastName())), nil
}

// Profile omits inaccessible users. The service restores membership order by ID.
func (p profileClient) VisibleProfiles(ctx context.Context, viewerID string, ids []string) (map[string]service.PublicProfile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rpcCtx, cancel := context.WithTimeout(ctx, profileTimeout)
	defer cancel()
	response, err := p.client.BatchGetPublicProfiles(rpcCtx, &profilev1.BatchGetPublicProfilesRequest{
		ViewerId: viewerID, UserIds: ids,
	})
	if err != nil {
		return nil, profileLookupError(ctx, err)
	}
	if response == nil {
		return nil, fmt.Errorf("%w: missing batch", service.ErrInvalidProfileResponse)
	}

	requested := make(map[string]string, len(ids))
	for _, id := range ids {
		requested[strings.ToLower(id)] = id
	}
	visible := make(map[string]service.PublicProfile, len(ids))
	for _, profile := range response.GetProfiles() {
		key := strings.ToLower(profile.GetUserId())
		id, ok := requested[key]
		if !ok {
			return nil, fmt.Errorf("%w: unexpected or duplicate user ID", service.ErrInvalidProfileResponse)
		}
		delete(requested, key)
		visible[id] = service.PublicProfile{
			DisplayName: profile.GetDisplayName(),
			AvatarURL:   profile.AvatarUrl,
		}
	}
	return visible, nil
}

// A Profile timeout is a dependency failure unless the caller's own context ended.
func profileLookupError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w: %w", service.ErrProfilesUnavailable, err)
}
