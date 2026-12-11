package auth

import (
	"context"
	"time"

	authv1 "github.com/lasagna67/mirea-match/backend/api/gen/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const authRPCTimeout = 3 * time.Second

type grpcAuth struct {
	client authv1.AuthServiceClient
}

func NewGRPCHandler(
	client authv1.AuthServiceClient,
	allowedOrigins []string,
	profileState func(context.Context, string) (string, error),
) Handler {
	return Handler{
		Backend:        grpcAuth{client: client},
		AllowedOrigins: allowedOrigins,
		ProfileState:   profileState,
	}
}

func (b grpcAuth) Login(ctx context.Context, email, password string) (IssuedSession, error) {
	ctx, cancel := context.WithTimeout(ctx, authRPCTimeout)
	defer cancel()
	response, err := b.client.Login(ctx, &authv1.LoginRequest{Email: email, Password: password})
	if err != nil {
		return IssuedSession{}, err
	}
	return fromIssuedSession(response.GetIssuedSession(), time.Now())
}

func (b grpcAuth) Refresh(ctx context.Context, token string) (IssuedSession, error) {
	ctx, cancel := context.WithTimeout(ctx, authRPCTimeout)
	defer cancel()
	response, err := b.client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: token})
	if err != nil {
		return IssuedSession{}, err
	}
	return fromIssuedSession(response.GetIssuedSession(), time.Now())
}

func (b grpcAuth) Logout(ctx context.Context, accessToken, refreshToken string) error {
	ctx, cancel := context.WithTimeout(ctx, authRPCTimeout)
	defer cancel()
	_, err := b.client.Logout(ctx, &authv1.LogoutRequest{AccessToken: accessToken, RefreshToken: refreshToken})
	return err
}

func (b grpcAuth) CurrentSession(ctx context.Context, token string) (SessionInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, authRPCTimeout)
	defer cancel()
	response, err := b.client.CurrentSession(ctx, &authv1.CurrentSessionRequest{AccessToken: token})
	if err != nil {
		return SessionInfo{}, err
	}
	return fromSession(response.GetSession(), time.Now())
}

func fromIssuedSession(issued *authv1.IssuedSession, now time.Time) (IssuedSession, error) {
	info, err := fromSession(issued.GetSession(), now)
	if err != nil {
		return IssuedSession{}, err
	}
	refreshTTL, err := remainingSeconds(issued.GetSession().GetRefreshExpiresAt(), now)
	if err != nil {
		return IssuedSession{}, err
	}
	return IssuedSession{
		Info: info, AccessToken: issued.GetAccessToken(), RefreshToken: issued.GetRefreshToken(), RefreshExpiresIn: refreshTTL,
	}, nil
}

func fromSession(session *authv1.Session, now time.Time) (SessionInfo, error) {
	user := session.GetUser()
	var role string
	switch user.GetRole() {
	case authv1.Role_ROLE_STUDENT:
		role = "STUDENT"
	case authv1.Role_ROLE_TEACHER:
		role = "TEACHER"
	case authv1.Role_ROLE_ADMIN:
		role = "ADMIN"
	default:
		return SessionInfo{}, status.Error(codes.Internal, "Auth returned an invalid account role")
	}
	accessTTL, err := remainingSeconds(session.GetAccessExpiresAt(), now)
	if err != nil {
		return SessionInfo{}, err
	}
	return SessionInfo{
		Account:   Account{UserID: user.GetId(), Email: user.GetEmail(), Roles: []string{role}},
		CSRFToken: session.GetCsrfToken(), AccessExpiresIn: accessTTL,
	}, nil
}

func remainingSeconds(expiresAt *timestamppb.Timestamp, now time.Time) (int, error) {
	if err := expiresAt.CheckValid(); err != nil {
		return 0, status.Error(codes.Internal, "Auth returned an invalid expiration time")
	}
	remaining := expiresAt.AsTime().Sub(now)
	if remaining <= 0 {
		return 0, status.Error(codes.Unauthenticated, "session expired")
	}
	seconds := remaining / time.Second
	if remaining%time.Second != 0 {
		seconds++
	}
	return int(seconds), nil
}
