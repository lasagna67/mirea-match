package event

import (
	"context"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpdto"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"net/http"
)

type Backend interface {
	GetEvent(ctx context.Context, userID, eventID string) (Detail, error)
	CreateEvent(ctx context.Context, authorID string, input CreateInput) (Detail, error)
	DeleteEvent(ctx context.Context, authorID, eventID string) error
	UpdateEvent(ctx context.Context, authorID, eventID string, input UpdateInput) (Detail, error)
	ListEventMembers(ctx context.Context, userID, eventID string, pagination httpinput.Pagination) (MemberPage, error)
	JoinEvent(ctx context.Context, userID, eventID string) error
	LeaveEvent(ctx context.Context, userID, eventID string) error
	RejectEventMember(ctx context.Context, authorID, eventID, studentID string) error
}

type MemberChatBackend interface {
	// OpenMemberChat checks ownership and membership in Event before calling Chat.
	OpenMemberChat(ctx context.Context, authorID, eventID, studentID string) (result httpdto.Chat, created bool, err error)
}

type ListHandler struct {
	ListEvents func(ctx context.Context, query ListQuery) (Page, error)
}

type Handler struct {
	ListHandler
	Backend    Backend
	MemberChat MemberChatBackend
}

func (h Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/events", h.ListHandler)
	mux.HandleFunc("GET /api/v1/events/{eventId}", h.get)
	mux.HandleFunc("POST /api/v1/events", requireOrganizer(middleware.RequireCSRF(h.create)))
	mux.HandleFunc("DELETE /api/v1/events/{eventId}", requireOrganizer(middleware.RequireCSRF(h.deleteEvent)))
	mux.HandleFunc("PATCH /api/v1/events/{eventId}", requireOrganizer(middleware.RequireCSRF(h.update)))
	mux.HandleFunc("GET /api/v1/events/{eventId}/members", h.listMembers)
	mux.HandleFunc("PUT /api/v1/events/{eventId}/members/me", middleware.RequireCSRF(h.join))
	mux.HandleFunc("DELETE /api/v1/events/{eventId}/members/me", middleware.RequireCSRF(h.leave))
	mux.HandleFunc("DELETE /api/v1/events/{eventId}/members/{studentId}", middleware.RequireCSRF(h.rejectMember))
	mux.HandleFunc("POST /api/v1/events/{eventId}/members/{studentId}/chat", requireOrganizer(middleware.RequireCSRF(h.openMemberChat)))
}
