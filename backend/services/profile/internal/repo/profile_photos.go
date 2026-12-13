package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

const maxProfilePhotos = 3

// GetProfilePhotos reads a user's photos in position order.
func (r *PostgresRepository) GetProfilePhotos(ctx context.Context, userID string) ([]dto.ProfilePhoto, error) {
	if r.db == nil {
		return nil, profileerrors.ErrDatabaseUnavailable
	}

	const query = `
		SELECT photo.id::text, photo.position, photo.image_s3_link
		FROM profiles p
		LEFT JOIN profile_photos photo ON photo.profile_id = p.id
		WHERE p.user_id = $1::text::uuid
		ORDER BY photo.position`
	rows, err := r.db.Pool().Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get profile photos: %w", err)
	}
	defer rows.Close()

	photos := make([]dto.ProfilePhoto, 0, maxProfilePhotos)
	found := false
	for rows.Next() {
		found = true
		var id, imageLink *string
		var position *int
		if err := rows.Scan(&id, &position, &imageLink); err != nil {
			return nil, fmt.Errorf("scan profile photo: %w", err)
		}
		if id != nil {
			photos = append(photos, dto.ProfilePhoto{ID: *id, Position: *position, ImageLink: *imageLink})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get profile photos: %w", err)
	}
	if !found {
		return nil, profileerrors.ErrProfileNotFound
	}
	return photos, nil
}

// SaveProfilePhoto replaces an existing slot or appends the next one.
func (r *PostgresRepository) SaveProfilePhoto(ctx context.Context, userID string, position int, imageLink string) (dto.ProfilePhoto, error) {
	if r.db == nil {
		return dto.ProfilePhoto{}, profileerrors.ErrDatabaseUnavailable
	}
	if position < 1 || position > maxProfilePhotos || strings.TrimSpace(imageLink) == "" {
		return dto.ProfilePhoto{}, profileerrors.ErrInvalidProfilePhoto
	}

	const query = `
		INSERT INTO profile_photos (profile_id, position, image_s3_link)
		SELECT $1::text::uuid, $2::int, $3::text
		WHERE $2 = 1 OR EXISTS (
			SELECT 1 FROM profile_photos WHERE profile_id = $1::text::uuid AND position = $2 - 1
		)
		ON CONFLICT (profile_id, position) DO UPDATE SET image_s3_link = EXCLUDED.image_s3_link
		RETURNING id::text, position, image_s3_link`
	var photo dto.ProfilePhoto
	err := pgx.BeginFunc(ctx, r.db.Pool(), func(tx pgx.Tx) error {
		profileID, err := lockPhotoProfile(ctx, tx, userID)
		if err != nil {
			return err
		}
		const findPrevious = `
			SELECT COALESCE((SELECT image_s3_link
			FROM profile_photos WHERE profile_id = $1::text::uuid AND position = $2), '')`
		var previous string
		if err := tx.QueryRow(ctx, findPrevious, profileID, position).Scan(&previous); err != nil {
			return fmt.Errorf("read previous profile photo: %w", err)
		}
		err = tx.QueryRow(ctx, query, profileID, position, imageLink).Scan(&photo.ID, &photo.Position, &photo.ImageLink)
		if errors.Is(err, pgx.ErrNoRows) {
			return profileerrors.ErrPhotoPositionUnavailable
		}
		if err != nil {
			return fmt.Errorf("save profile photo: %w", err)
		}
		if previous != imageLink {
			if err := queuePreviousPhoto(ctx, tx, userID, previous); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM profile_photo_cleanup WHERE object_key = $1`, imageLink); err != nil {
			return fmt.Errorf("keep saved profile photo: %w", err)
		}
		if position == 1 {
			return syncProfileAvatar(ctx, tx, profileID)
		}
		return nil
	})
	if err != nil {
		return dto.ProfilePhoto{}, err
	}
	return photo, nil
}

// DeleteProfilePhoto removes a slot and shifts the later photos down without changing their IDs.
func (r *PostgresRepository) DeleteProfilePhoto(ctx context.Context, userID string, position int) error {
	if r.db == nil {
		return profileerrors.ErrDatabaseUnavailable
	}
	if position < 1 || position > maxProfilePhotos {
		return profileerrors.ErrInvalidProfilePhoto
	}

	return pgx.BeginFunc(ctx, r.db.Pool(), func(tx pgx.Tx) error {
		profileID, err := lockPhotoProfile(ctx, tx, userID)
		if err != nil {
			return err
		}
		const deleteSlot = `
			DELETE FROM profile_photos WHERE profile_id = $1::text::uuid AND position = $2
			RETURNING image_s3_link`
		var removed string
		err = tx.QueryRow(ctx, deleteSlot, profileID, position).Scan(&removed)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("delete profile photo: %w", err)
		}
		if err := queuePreviousPhoto(ctx, tx, userID, removed); err != nil {
			return err
		}
		// Move each slot into the empty position so the unique constraint holds throughout.
		const shift = `
			UPDATE profile_photos SET position = $2::int - 1
			WHERE profile_id = $1::text::uuid AND position = $2`
		for next := position + 1; next <= maxProfilePhotos; next++ {
			if _, err := tx.Exec(ctx, shift, profileID, next); err != nil {
				return fmt.Errorf("shift profile photo: %w", err)
			}
		}
		if position == 1 {
			return syncProfileAvatar(ctx, tx, profileID)
		}
		return nil
	})
}

// SetAvatarLink keeps the legacy avatar route on the same first photo slot.
func (r *PostgresRepository) SetAvatarLink(ctx context.Context, userID string, link *string) error {
	if link == nil {
		return r.DeleteProfilePhoto(ctx, userID, 1)
	}
	_, err := r.SaveProfilePhoto(ctx, userID, 1, *link)
	return err
}

// lockPhotoProfile serializes changes to photo positions for the same profile.
func lockPhotoProfile(ctx context.Context, tx pgx.Tx, userID string) (string, error) {
	const query = `SELECT id::text FROM profiles WHERE user_id = $1::text::uuid FOR UPDATE`
	var profileID string
	err := tx.QueryRow(ctx, query, userID).Scan(&profileID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", profileerrors.ErrProfileNotFound
	}
	if err != nil {
		return "", fmt.Errorf("lock profile for photo change: %w", err)
	}
	return profileID, nil
}

func syncProfileAvatar(ctx context.Context, tx pgx.Tx, profileID string) error {
	const query = `
		WITH avatar AS (
			SELECT (SELECT image_s3_link FROM profile_photos
			        WHERE profile_id = $1::text::uuid AND position = 1) AS link
		)
		UPDATE profiles SET image_s3_link = avatar.link, updated_at = now()
		FROM avatar
		WHERE id = $1::text::uuid AND image_s3_link IS DISTINCT FROM avatar.link`
	if _, err := tx.Exec(ctx, query, profileID); err != nil {
		return fmt.Errorf("sync profile avatar: %w", err)
	}
	return nil
}
