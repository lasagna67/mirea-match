package handler_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	authv1 "github.com/lasagna67/mirea-match/backend/api/proto/auth/v1"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
	redisinfra "github.com/lasagna67/mirea-match/backend/services/auth/pkg/redis"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// Use disposable PostgreSQL and Redis instances with Auth migrations applied to PostgreSQL.
func TestAuthRPCs(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_POSTGRES_DSN")
	redisURL := os.Getenv("AUTH_TEST_REDIS_URL")
	if dsn == "" || redisURL == "" {
		t.Skip("set AUTH_TEST_POSTGRES_DSN and AUTH_TEST_REDIS_URL to run Auth integration tests")
	}
	cache, err := redisinfra.NewRedis(redisURL)
	if err != nil {
		t.Fatal("invalid Auth test Redis URL")
	}
	t.Cleanup(func() { _ = cache.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid Auth test DSN")
	}
	t.Cleanup(pool.Close)
	client := startAuthRPCs(t, repo.NewUsers(pool), repo.NewSessions(cache.Client()))

	var random [8]byte
	rand.Read(random[:])
	suffix := hex.EncodeToString(random[:]) + "@example.test"
	teacherEmail, studentEmail, adminEmail := "teacher-"+suffix, "student-"+suffix, "admin-"+suffix
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email = ANY($1)", []string{teacherEmail, studentEmail, adminEmail}); err != nil {
			t.Errorf("clean up test users: %v", err)
		}
	})

	const password = "пример-пароля"
	register := &authv1.RegisterRequest{Email: strings.ToUpper(teacherEmail), Password: password, Role: authv1.Role_ROLE_ADMIN}
	_, err = client.Register(ctx, register)
	requireCode(t, err, codes.InvalidArgument)
	register.Role = authv1.Role_ROLE_TEACHER
	teacher, err := client.Register(ctx, register)
	requireCode(t, err, codes.OK)
	user := teacher.GetUser()
	if user.GetId() == "" || user.GetEmail() != teacherEmail || user.GetRole() != authv1.Role_ROLE_TEACHER ||
		user.GetCreatedAt() == nil || user.GetUpdatedAt() == nil {
		t.Fatal("registration returned an invalid user")
	}
	register.Email = teacherEmail
	_, err = client.Register(ctx, register)
	requireCode(t, err, codes.AlreadyExists)
	register.Email, register.Role = studentEmail, authv1.Role_ROLE_STUDENT
	student, err := client.Register(ctx, register)
	requireCode(t, err, codes.OK)
	if student.GetUser().GetRole() != authv1.Role_ROLE_STUDENT {
		t.Fatal("student registration returned the wrong role")
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, role)
		SELECT $1, password_hash, 'admin' FROM users WHERE email = $2
	`, adminEmail, studentEmail); err != nil {
		t.Fatal(err)
	}
	admin, err := client.Login(ctx, &authv1.LoginRequest{Email: adminEmail, Password: password})
	requireCode(t, err, codes.OK)
	if admin.GetIssuedSession().GetSession().GetUser().GetRole() != authv1.Role_ROLE_ADMIN {
		t.Fatal("database-created administrator returned the wrong role")
	}

	login := &authv1.LoginRequest{Email: strings.ToUpper(teacherEmail), Password: password}
	original, err := client.Login(ctx, login)
	requireCode(t, err, codes.OK)
	other, err := client.Login(ctx, login)
	requireCode(t, err, codes.OK)
	tokens := original.GetIssuedSession()
	current, err := client.CurrentSession(ctx, &authv1.CurrentSessionRequest{AccessToken: tokens.GetAccessToken()})
	requireCode(t, err, codes.OK)
	if current.GetSession().GetUser().GetId() != user.GetId() || current.GetSession().GetCsrfToken() == "" {
		t.Fatal("current session returned an invalid account or CSRF token")
	}

	rotated := refreshOnce(t, ctx, client, tokens.GetRefreshToken())
	if !rotated.GetSession().GetRefreshExpiresAt().AsTime().Equal(tokens.GetSession().GetRefreshExpiresAt().AsTime()) {
		t.Fatal("refresh changed the absolute session expiration")
	}
	_, err = client.CurrentSession(ctx, &authv1.CurrentSessionRequest{AccessToken: tokens.GetAccessToken()})
	requireCode(t, err, codes.Unauthenticated)

	_, err = client.Logout(ctx, &authv1.LogoutRequest{RefreshToken: rotated.GetRefreshToken()})
	requireCode(t, err, codes.OK)
	_, err = client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: rotated.GetRefreshToken()})
	requireCode(t, err, codes.Unauthenticated)

	another, err := client.Login(ctx, login)
	requireCode(t, err, codes.OK)

	const newPassword = "новый-пароль"
	_, err = client.ChangePassword(ctx, &authv1.ChangePasswordRequest{
		AccessToken: other.GetIssuedSession().GetAccessToken(), CurrentPassword: password, NewPassword: newPassword,
	})
	requireCode(t, err, codes.OK)
	_, err = client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: other.GetIssuedSession().GetRefreshToken()})
	requireCode(t, err, codes.Unauthenticated)
	_, err = client.CurrentSession(ctx, &authv1.CurrentSessionRequest{AccessToken: another.GetIssuedSession().GetAccessToken()})
	requireCode(t, err, codes.Unauthenticated)
	_, err = client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: another.GetIssuedSession().GetRefreshToken()})
	requireCode(t, err, codes.Unauthenticated)
	_, err = client.CurrentSession(ctx, &authv1.CurrentSessionRequest{AccessToken: admin.GetIssuedSession().GetAccessToken()})
	requireCode(t, err, codes.OK)
	_, err = client.Login(ctx, login)
	requireCode(t, err, codes.Unauthenticated)
	login.Password = newPassword
	updated, err := client.Login(ctx, login)
	requireCode(t, err, codes.OK)
	if !updated.GetIssuedSession().GetSession().GetUser().GetUpdatedAt().AsTime().After(user.GetUpdatedAt().AsTime()) {
		t.Fatal("password change did not update the account timestamp")
	}
}

func startAuthRPCs(t *testing.T, users *repo.Users, sessions *repo.Sessions) authv1.AuthServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	authv1.RegisterAuthServiceServer(server, handler.NewAuthServer(service.NewAuth(users, sessions)))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///auth",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return authv1.NewAuthServiceClient(conn)
}

func refreshOnce(t *testing.T, ctx context.Context, client authv1.AuthServiceClient, token string) *authv1.IssuedSession {
	t.Helper()
	type result struct {
		response *authv1.RefreshResponse
		err      error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			response, err := client.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: token})
			results <- result{response, err}
		}()
	}
	first, second := <-results, <-results
	if first.err != nil {
		first, second = second, first
	}
	requireCode(t, first.err, codes.OK)
	requireCode(t, second.err, codes.Unauthenticated)
	return first.response.GetIssuedSession()
}

func requireCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if got := status.Code(err); got != want {
		t.Fatalf("gRPC status = %v, want %v", got, want)
	}
}
