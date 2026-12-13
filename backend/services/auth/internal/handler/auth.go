package handler

import (
	"context"
	"errors"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	auth *service.Auth
}

func NewAuthServer(auth *service.Auth) *AuthServer {
	return &AuthServer{auth: auth}
}

func (h *AuthServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	user, err := h.auth.Register(ctx, req.GetEmail(), req.GetPassword(), serviceRole(req.GetRole()))
	if err != nil {
		return nil, rpcError(err)
	}
	return &authv1.RegisterResponse{User: protoUser(user)}, nil
}

func (h *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	session, err := h.auth.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, rpcError(err)
	}
	return &authv1.LoginResponse{IssuedSession: protoIssuedSession(session)}, nil
}

func (h *AuthServer) Refresh(ctx context.Context, req *authv1.RefreshRequest) (*authv1.RefreshResponse, error) {
	session, err := h.auth.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, rpcError(err)
	}
	return &authv1.RefreshResponse{IssuedSession: protoIssuedSession(session)}, nil
}

func (h *AuthServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	if err := h.auth.Logout(ctx, req.GetAccessToken(), req.GetRefreshToken()); err != nil {
		return nil, rpcError(err)
	}
	return &authv1.LogoutResponse{}, nil
}

func (h *AuthServer) CurrentSession(ctx context.Context, req *authv1.CurrentSessionRequest) (*authv1.CurrentSessionResponse, error) {
	session, err := h.auth.CurrentSession(ctx, req.GetAccessToken())
	if err != nil {
		return nil, rpcError(err)
	}
	return &authv1.CurrentSessionResponse{Session: protoSession(session)}, nil
}

func (h *AuthServer) ChangePassword(ctx context.Context, req *authv1.ChangePasswordRequest) (*authv1.ChangePasswordResponse, error) {
	if err := h.auth.ChangePassword(ctx, req.GetAccessToken(), req.GetCurrentPassword(), req.GetNewPassword()); err != nil {
		return nil, rpcError(err)
	}
	return &authv1.ChangePasswordResponse{}, nil
}

func (h *AuthServer) ListStudentIds(ctx context.Context, req *authv1.ListStudentIdsRequest) (*authv1.ListStudentIdsResponse, error) {
	ids, hasMore, err := h.auth.ListStudentIDs(ctx, req.GetViewerId(), req.GetAfterId(), req.GetCandidateId(), int(req.GetLimit()))
	if err != nil {
		return nil, rpcError(err)
	}
	return &authv1.ListStudentIdsResponse{UserIds: ids, HasMore: hasMore}, nil
}

func protoUser(user service.User) *authv1.User {
	return &authv1.User{
		Id:        user.ID,
		Email:     user.Email,
		Role:      protoRole(user.Role),
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}
}

func protoSession(session service.Session) *authv1.Session {
	return &authv1.Session{
		User:             protoUser(session.User),
		CsrfToken:        session.CSRFToken,
		AccessExpiresAt:  timestamppb.New(session.AccessExpiresAt),
		RefreshExpiresAt: timestamppb.New(session.RefreshExpiresAt),
	}
}

func protoIssuedSession(session service.IssuedSession) *authv1.IssuedSession {
	return &authv1.IssuedSession{
		Session:      protoSession(session.Session),
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
	}
}

func serviceRole(role authv1.Role) service.Role {
	switch role {
	case authv1.Role_ROLE_STUDENT:
		return service.RoleStudent
	case authv1.Role_ROLE_TEACHER:
		return service.RoleTeacher
	case authv1.Role_ROLE_ADMIN:
		return service.RoleAdmin
	default:
		return ""
	}
}

func protoRole(role service.Role) authv1.Role {
	switch role {
	case service.RoleStudent:
		return authv1.Role_ROLE_STUDENT
	case service.RoleTeacher:
		return authv1.Role_ROLE_TEACHER
	case service.RoleAdmin:
		return authv1.Role_ROLE_ADMIN
	default:
		return authv1.Role_ROLE_UNSPECIFIED
	}
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, service.ErrInvalidInput.Error())
	case errors.Is(err, service.ErrInvalidStudentPage):
		return status.Error(codes.InvalidArgument, service.ErrInvalidStudentPage.Error())
	case errors.Is(err, service.ErrEmailTaken):
		return status.Error(codes.AlreadyExists, service.ErrEmailTaken.Error())
	case errors.Is(err, service.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, service.ErrUnauthenticated.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, context.Canceled.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, context.DeadlineExceeded.Error())
	default:
		return status.Error(codes.Internal, "auth operation failed")
	}
}
