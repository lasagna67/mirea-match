package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lasagna67/mirea-match/backend/services/auth/internal/service"
)

type Users struct {
	pool *pgxpool.Pool
}

func NewUsers(pool *pgxpool.Pool) *Users {
	return &Users{pool: pool}
}

func (r *Users) CreateUser(ctx context.Context, email, passwordHash string, role service.Role) (service.User, error) {
	const query = `
		INSERT INTO users (email, password_hash, role)
		VALUES (lower($1), $2, $3)
		RETURNING id::text, email, role, created_at, updated_at
	`
	var user service.User
	err := r.pool.QueryRow(ctx, query, email, passwordHash, role).Scan(userFields(&user)...)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return service.User{}, service.ErrEmailTaken
	}
	if err != nil {
		return service.User{}, fmt.Errorf("create auth user: %w", err)
	}
	return user, nil
}

func (r *Users) FindCredentials(ctx context.Context, email string) (service.Credentials, error) {
	const query = `
		SELECT id::text, email, role, created_at, updated_at, password_hash
		FROM users WHERE lower(email) = lower($1)
	`
	return scanCredentials(r.pool.QueryRow(ctx, query, email))
}

func (r *Users) FindCredentialsByID(ctx context.Context, id string) (service.Credentials, error) {
	const query = `
		SELECT id::text, email, role, created_at, updated_at, password_hash
		FROM users WHERE id = $1::text::uuid
	`
	return scanCredentials(r.pool.QueryRow(ctx, query, id))
}

func (r *Users) ListStudentIDs(ctx context.Context, viewerID, afterID, candidateID string, limit int) ([]string, error) {
	const query = `
		SELECT id::text FROM users
		WHERE role = 'student' AND id <> $1::text::uuid
		  AND ($2::text = '' OR id > NULLIF($2, '')::uuid)
		  AND ($3::text = '' OR id = NULLIF($3, '')::uuid)
		ORDER BY id LIMIT $4
	`
	rows, err := r.pool.Query(ctx, query, viewerID, afterID, candidateID, limit)
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read student IDs: %w", err)
	}
	return ids, nil
}

func scanCredentials(row pgx.Row) (service.Credentials, error) {
	var credentials service.Credentials
	err := row.Scan(append(userFields(&credentials.User), &credentials.PasswordHash)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Credentials{}, service.ErrUnauthenticated
	}
	if err != nil {
		return service.Credentials{}, fmt.Errorf("read auth credentials: %w", err)
	}
	return credentials, nil
}

func (r *Users) UpdatePassword(ctx context.Context, userID, oldHash, newHash string) error {
	const query = `
		UPDATE users SET password_hash = $3, updated_at = now()
		WHERE id = $1::text::uuid AND password_hash = $2
	`
	result, err := r.pool.Exec(ctx, query, userID, oldHash, newHash)
	if err != nil {
		return fmt.Errorf("update auth password: %w", err)
	}
	if result.RowsAffected() == 0 {
		return service.ErrUnauthenticated
	}
	return nil
}

func userFields(user *service.User) []any {
	return []any{&user.ID, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt}
}
