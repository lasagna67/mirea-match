package grpc

import (
	"context"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) UpsertPushSubscription(ctx context.Context, req *notificationv1.UpsertPushSubscriptionRequest) (*notificationv1.UpsertPushSubscriptionResponse, error) {
	userID := req.GetUserId()
	if !domain.ValidID(userID) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	keys := req.GetKeys()
	if keys == nil {
		return nil, fieldError(domain.ValidationError{Field: "keys"})
	}
	id, err := h.notifications.UpsertPushSubscription(ctx, domain.PushSubscription{
		UserID: userID, Endpoint: req.GetEndpoint(),
		Keys: domain.PushSubscriptionKeys{P256DH: keys.GetP256Dh(), Auth: keys.GetAuth()},
	})
	if err != nil {
		return nil, toGRPCError(err)
	}
	return &notificationv1.UpsertPushSubscriptionResponse{SubscriptionId: id}, nil
}

func (h *Handler) DeletePushSubscription(ctx context.Context, req *notificationv1.DeletePushSubscriptionRequest) (*notificationv1.DeletePushSubscriptionResponse, error) {
	userID, subscriptionID := req.GetUserId(), req.GetSubscriptionId()
	if !domain.ValidID(userID) {
		return nil, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	if !domain.ValidID(subscriptionID) {
		return nil, fieldError(domain.ValidationError{Field: "subscriptionId"})
	}
	if err := h.notifications.DeletePushSubscription(ctx, userID, subscriptionID); err != nil {
		return nil, toGRPCError(err)
	}
	return &notificationv1.DeletePushSubscriptionResponse{}, nil
}
