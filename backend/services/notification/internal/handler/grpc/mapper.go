package grpc

import (
	"unicode/utf8"

	notificationv1 "github.com/lasagna67/mirea-match/backend/api/gen/notification/v1"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/domain"
	"github.com/lasagna67/mirea-match/backend/services/notification/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toListRequest(req *notificationv1.ListNotificationsRequest) (service.ListRequest, error) {
	if !domain.ValidID(req.GetUserId()) {
		return service.ListRequest{}, status.Error(codes.Unauthenticated, "verified user ID is required")
	}
	cursor := req.GetCursor()
	if !utf8.ValidString(cursor) || utf8.RuneCountInString(cursor) > 2048 {
		return service.ListRequest{}, fieldError(domain.ValidationError{Field: "cursor"})
	}
	limit := int(req.GetLimit())
	switch {
	case limit < 0 || limit > 100:
		return service.ListRequest{}, fieldError(domain.ValidationError{Field: "limit"})
	case limit == 0:
		limit = 20
	}
	return service.ListRequest{
		UserID: req.GetUserId(), UnreadOnly: req.GetUnreadOnly(), Cursor: cursor, Limit: limit,
	}, nil
}

func toNotificationList(page service.NotificationPage) *notificationv1.ListNotificationsResponse {
	response := &notificationv1.ListNotificationsResponse{
		Items: make([]*notificationv1.Notification, 0, len(page.Items)), NextCursor: page.NextCursor, UnreadCount: page.UnreadCount,
	}
	for _, item := range page.Items {
		response.Items = append(response.Items, toNotification(item))
	}
	return response
}

func toNotification(item domain.Notification) *notificationv1.Notification {
	response := &notificationv1.Notification{
		NotificationId: item.ID, CategoryCode: item.CategoryCode, Title: item.Title, Content: item.Content,
		Payload: &notificationv1.NotificationContext{
			UserId: item.Payload.UserID, EventId: item.Payload.EventID, MatchId: item.Payload.MatchID,
			ChatId: item.Payload.ChatID, MessageId: item.Payload.MessageID, ReportId: item.Payload.ReportID,
		},
		CreatedAt: timestamppb.New(item.CreatedAt),
	}
	if item.ReadAt != nil {
		response.ReadAt = timestamppb.New(*item.ReadAt)
	}
	return response
}
