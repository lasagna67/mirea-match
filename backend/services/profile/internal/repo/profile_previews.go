package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

// GetProfilePreviews reads only the fields needed for previews and excludes blocks in either direction.
func (r *PostgresRepository) GetProfilePreviews(ctx context.Context, viewerID string, userIDs []string) ([]dto.Profile, error) {
	if r.db == nil {
		return nil, profileerrors.ErrDatabaseUnavailable
	}
	const query = `
		WITH requested AS (
			SELECT user_id::uuid AS user_id, min(position) AS position
			FROM unnest($2::text[]) WITH ORDINALITY AS input(user_id, position)
			GROUP BY user_id::uuid
		)
		SELECT p.user_id::text, p.first_name, p.last_name, p.image_s3_link, p.profile_access::text
		FROM requested
		JOIN profiles p ON p.user_id = requested.user_id
		WHERE NOT EXISTS (
			SELECT 1 FROM profile_blocks b
			WHERE b.blocker_user_id = $1::text::uuid AND b.blocked_user_id = p.user_id
		) AND NOT EXISTS (
			SELECT 1 FROM profile_blocks b
			WHERE b.blocker_user_id = p.user_id AND b.blocked_user_id = $1::text::uuid
		)
		ORDER BY requested.position`
	rows, err := r.db.Pool().Query(ctx, query, viewerID, userIDs)
	if err != nil {
		return nil, fmt.Errorf("read profile previews: %w", err)
	}
	profiles, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dto.Profile, error) {
		var profile dto.Profile
		err := row.Scan(&profile.UserID, &profile.FirstName, &profile.LastName, &profile.AvatarLink, &profile.Privacy.ProfileAccess)
		return profile, err
	})
	if err != nil {
		return nil, fmt.Errorf("read profile previews: %w", err)
	}
	return profiles, nil
}
