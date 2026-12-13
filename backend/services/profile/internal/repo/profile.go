package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/pkg/postgres"
)

type Repository interface {
	GetProfile(ctx context.Context, userID string) (dto.Profile, error)
	GetProfilePreviews(ctx context.Context, viewerID string, userIDs []string) ([]dto.Profile, error)
	ReplaceProfile(ctx context.Context, userID string, changes dto.Changes) (profile dto.Profile, created bool, err error)
	UpdateProfile(ctx context.Context, userID string, changes dto.Changes) (dto.Profile, error)
	UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error)
	SetAvatarLink(ctx context.Context, userID string, link *string) error
	SaveProfilePhoto(ctx context.Context, userID string, position int, imageLink string) (dto.ProfilePhoto, error)
	GetProfilePhotos(ctx context.Context, userID string) ([]dto.ProfilePhoto, error)
	DeleteProfilePhoto(ctx context.Context, userID string, position int) error
	SchedulePhotoCleanup(ctx context.Context, key string, delay time.Duration) error
	SetResumeLink(ctx context.Context, userID string, link *string, verify func(context.Context, string) error) error
	GetCatalogTerms(ctx context.Context, kind dto.CatalogKind, ids []string) ([]dto.CatalogTerm, error)
	ListCatalog(ctx context.Context, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error)
	SearchTags(ctx context.Context, query dto.CatalogQuery) (dto.CatalogPage, error)
	CreateCatalogTerm(ctx context.Context, kind dto.CatalogKind, term dto.CatalogTermInput) (result dto.CatalogTerm, created bool, err error)
}

type PostgresRepository struct {
	db *postgres.Postgres
}

var _ Repository = (*PostgresRepository)(nil)

func NewRepository(db *postgres.Postgres) *PostgresRepository {
	return &PostgresRepository{db: db}
}

type profileQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// GetProfile reads the profile, linked IDs and global tag types in a single snapshot.
func (r *PostgresRepository) GetProfile(ctx context.Context, userID string) (dto.Profile, error) {
	if r.db == nil {
		return dto.Profile{}, profileerrors.ErrDatabaseUnavailable
	}
	return getProfile(ctx, r.db.Pool(), userID)
}

func getProfile(ctx context.Context, db profileQuerier, userID string) (dto.Profile, error) {
	const query = `
		SELECT p.id::text, p.user_id::text, p.first_name, p.last_name,
		       p.academic_group, p.course, p.institute, p.description, p.image_s3_link,
		       p.resume_s3_link, p.telegram, p.portfolio_url,
		       p.profile_access::text, p.discovery_enabled, p.show_academic_group,
		       p.created_at, p.updated_at,
		       COALESCE(linked_tags.ids, ARRAY[]::text[]),
		       COALESCE(linked_tags.global_types, ARRAY[]::text[]),
		       ARRAY(SELECT pg.goal_id::text FROM profile_goals pg
		             WHERE pg.profile_id = p.id ORDER BY pg.position, pg.goal_id),
		       ARRAY(SELECT ct.event_id::text FROM custom_tags ct
		             WHERE ct.profile_id = p.id ORDER BY ct.created_at, ct.event_id),
		       COALESCE((SELECT jsonb_agg(jsonb_build_object(
		           'ID', ph.id, 'Position', ph.position, 'ImageLink', ph.image_s3_link
		       ) ORDER BY ph.position) FROM profile_photos ph WHERE ph.profile_id = p.id), '[]'::jsonb)
		FROM profiles p
		CROSS JOIN LATERAL (
			SELECT array_agg(pt.tag_id::text ORDER BY pt.position, pt.tag_id) AS ids,
			       array_agg(DISTINCT t.type ORDER BY t.type) FILTER (WHERE t.event_id IS NULL) AS global_types
			FROM profile_tags pt
			JOIN tags t ON t.id = pt.tag_id
			WHERE pt.profile_id = p.id
		) linked_tags
		WHERE p.user_id = $1::text::uuid`

	var profile dto.Profile
	err := db.QueryRow(ctx, query, userID).Scan(
		&profile.ID, &profile.UserID, &profile.FirstName, &profile.LastName,
		&profile.AcademicGroup, &profile.Course, &profile.Institute, &profile.Description, &profile.AvatarLink,
		&profile.ResumeLink, &profile.Telegram, &profile.PortfolioURL,
		&profile.Privacy.ProfileAccess, &profile.Privacy.DiscoveryEnabled,
		&profile.Privacy.ShowAcademicGroup, &profile.CreatedAt, &profile.UpdatedAt,
		&profile.TagIDs, &profile.GlobalTagTypes, &profile.GoalIDs, &profile.InterestedEventIDs, &profile.Photos,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return dto.Profile{}, profileerrors.ErrProfileNotFound
	}
	if err != nil {
		return dto.Profile{}, fmt.Errorf("get profile: %w", err)
	}
	return profile, nil
}

func (r *PostgresRepository) ReplaceProfile(ctx context.Context, userID string, changes dto.Changes) (dto.Profile, bool, error) {
	return r.writeProfile(ctx, userID, changes, true)
}

func (r *PostgresRepository) UpdateProfile(ctx context.Context, userID string, changes dto.Changes) (dto.Profile, error) {
	profile, _, err := r.writeProfile(ctx, userID, changes, false)
	return profile, err
}

func (r *PostgresRepository) UpdatePrivacy(ctx context.Context, userID string, changes dto.PrivacyChanges) (dto.Privacy, error) {
	if r.db == nil {
		return dto.Privacy{}, profileerrors.ErrDatabaseUnavailable
	}

	const query = `
		UPDATE profiles SET
			discovery_enabled = COALESCE($2, discovery_enabled),
			show_academic_group = COALESCE($3, show_academic_group),
			profile_access = COALESCE($4::text::profile_access_mode, profile_access),
			updated_at = now()
		WHERE user_id = $1::text::uuid
		RETURNING discovery_enabled, show_academic_group, profile_access::text`

	var privacy dto.Privacy
	err := r.db.Pool().QueryRow(ctx, query,
		userID, changes.DiscoveryEnabled, changes.ShowAcademicGroup, changes.ProfileAccess,
	).Scan(&privacy.DiscoveryEnabled, &privacy.ShowAcademicGroup, &privacy.ProfileAccess)
	if errors.Is(err, pgx.ErrNoRows) {
		return dto.Privacy{}, profileerrors.ErrProfileNotFound
	}
	if err != nil {
		return dto.Privacy{}, fmt.Errorf("update profile privacy: %w", err)
	}
	return privacy, nil
}

// writeProfile locks the profile row before replacing any lists and reads the result before committing.
func (r *PostgresRepository) writeProfile(ctx context.Context, userID string, changes dto.Changes, replace bool) (dto.Profile, bool, error) {
	if r.db == nil {
		return dto.Profile{}, false, profileerrors.ErrDatabaseUnavailable
	}

	var profile dto.Profile
	var created bool
	err := pgx.BeginFunc(ctx, r.db.Pool(), func(tx pgx.Tx) error {
		// A trusted caller may still provision a missing profile with university data.
		if replace && changes.FirstName != nil && changes.LastName != nil {
			tag, err := tx.Exec(ctx, `
				INSERT INTO profiles (user_id, first_name, last_name)
				VALUES ($1::text::uuid, $2, $3)
				ON CONFLICT (user_id) DO NOTHING`, userID, changes.FirstName, changes.LastName)
			if err != nil {
				return fmt.Errorf("insert profile: %w", err)
			}
			created = tag.RowsAffected() == 1
		}

		var telegram, portfolioURL *string
		if changes.Telegram != nil {
			telegram = changes.Telegram.Value
		}
		if changes.PortfolioURL != nil {
			portfolioURL = changes.PortfolioURL.Value
		}
		var profileID string
		err := tx.QueryRow(ctx, `
			UPDATE profiles SET
				academic_group = CASE WHEN $6 THEN $2 ELSE academic_group END,
				course = CASE WHEN $6 THEN $3 ELSE course END,
				institute = CASE WHEN $6 THEN $4 ELSE institute END,
				description = CASE WHEN $7 THEN $5 ELSE COALESCE($5, description) END,
				telegram = CASE WHEN $7 OR $8 THEN $9 ELSE telegram END,
				portfolio_url = CASE WHEN $7 OR $10 THEN $11 ELSE portfolio_url END,
				updated_at = now()
			WHERE user_id = $1::text::uuid
			RETURNING id::text`,
			userID, changes.AcademicGroup, changes.Course, changes.Institute, changes.Bio,
			created, replace, changes.Telegram != nil, telegram, changes.PortfolioURL != nil, portfolioURL,
		).Scan(&profileID)
		if errors.Is(err, pgx.ErrNoRows) {
			return profileerrors.ErrProfileNotFound
		}
		if err != nil {
			return fmt.Errorf("update profile: %w", err)
		}

		if err := writeProfileLists(ctx, tx, profileID, changes, replace); err != nil {
			return err
		}
		profile, err = getProfile(ctx, tx, userID)
		return err
	})
	if err != nil {
		return dto.Profile{}, false, err
	}
	return profile, created, nil
}

func writeProfileLists(ctx context.Context, tx pgx.Tx, profileID string, changes dto.Changes, replace bool) error {
	lists := []struct {
		table, column string
		ids           *[]string
		ordered       bool
	}{
		{table: "profile_tags", column: "tag_id", ids: changes.TagIDs, ordered: true},
		{table: "profile_goals", column: "goal_id", ids: changes.GoalIDs, ordered: true},
		{table: "custom_tags", column: "event_id", ids: changes.InterestedEventIDs},
	}
	for _, list := range lists {
		if list.ids == nil && !replace {
			continue
		}
		if _, err := tx.Exec(ctx, "DELETE FROM "+list.table+" WHERE profile_id = $1::text::uuid", profileID); err != nil {
			return fmt.Errorf("clear %s: %w", list.table, err)
		}
		if list.ids == nil || len(*list.ids) == 0 {
			continue
		}

		columns, values := "profile_id, "+list.column, "$1::text::uuid, item.id::uuid"
		if list.ordered {
			columns += ", position"
			values += ", (item.ordinality - 1)::int"
		}
		query := "INSERT INTO " + list.table + " (" + columns + ") SELECT " + values +
			" FROM unnest($2::text[]) WITH ORDINALITY AS item(id, ordinality)"
		if _, err := tx.Exec(ctx, query, profileID, *list.ids); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				switch pgErr.ConstraintName {
				case "profile_tags_tag_id_fkey":
					return profileerrors.ErrUnknownProfileTag
				case "profile_goals_goal_id_fkey":
					return profileerrors.ErrUnknownProfileGoal
				}
			}
			return fmt.Errorf("save %s: %w", list.table, err)
		}
	}
	return nil
}

func catalogTable(kind dto.CatalogKind) (string, error) {
	switch kind {
	case dto.CatalogTags:
		return "tags", nil
	case dto.CatalogGoals:
		return "goals", nil
	default:
		return "", fmt.Errorf("%w: unknown catalog kind %q", profileerrors.ErrInvalidCatalogInput, kind)
	}
}

func catalogTagTypeColumn(kind dto.CatalogKind) string {
	if kind == dto.CatalogTags {
		return "term.type"
	}
	return "''::text"
}

func catalogColumns(kind dto.CatalogKind) string {
	return `term.id::text, term.title,
		CASE WHEN term.event_id IS NULL THEN 'GLOBAL' ELSE 'EVENT' END AS scope,
		COALESCE(term.event_id::text, '') AS event_id, term.origin, ` + catalogTagTypeColumn(kind) + ` AS tag_type`
}

func (r *PostgresRepository) ListCatalog(ctx context.Context, kind dto.CatalogKind, query dto.CatalogQuery) (dto.CatalogPage, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return dto.CatalogPage{}, err
	}
	if query.Limit < 1 || query.Limit > 100 {
		return dto.CatalogPage{}, profileerrors.ErrInvalidCatalogInput
	}
	filter := catalogFilterKey(kind, query)
	var after pgtype.UUID
	if query.Cursor != "" {
		after, err = decodeCatalogCursor(query.Cursor, filter)
		if err != nil {
			return dto.CatalogPage{}, err
		}
	}
	if r.db == nil {
		return dto.CatalogPage{}, profileerrors.ErrDatabaseUnavailable
	}

	sql := "SELECT " + catalogColumns(kind) + " FROM " + table + ` term
		WHERE (term.event_id IS NULL OR term.event_id = NULLIF($1::text, '')::uuid)
		  AND ($2::text = '' OR strpos(lower(term.title), lower($2)) > 0)
		  AND ($3::uuid IS NULL OR term.id > $3)
		  AND ($5::text = '' OR ` + catalogTagTypeColumn(kind) + ` = $5)
		ORDER BY term.id
		LIMIT $4`
	rows, err := r.db.Pool().Query(ctx, sql, query.EventID, query.Query, after, query.Limit+1, query.TagType)
	if err != nil {
		return dto.CatalogPage{}, fmt.Errorf("list %s catalog: %w", kind, err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[dto.CatalogTerm])
	if err != nil {
		return dto.CatalogPage{}, fmt.Errorf("read %s catalog: %w", kind, err)
	}
	page := dto.CatalogPage{Items: items}
	if len(items) > query.Limit {
		page.Items = items[:query.Limit]
		var id pgtype.UUID
		if err := id.Scan(page.Items[query.Limit-1].ID); err != nil {
			return dto.CatalogPage{}, fmt.Errorf("encode catalog cursor: %w", err)
		}
		cursor := encodeCatalogCursor(id, filter)
		page.NextCursor = &cursor
	}
	return page, nil
}

func (r *PostgresRepository) CreateCatalogTerm(ctx context.Context, kind dto.CatalogKind, term dto.CatalogTermInput) (dto.CatalogTerm, bool, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return dto.CatalogTerm{}, false, err
	}
	if r.db == nil {
		return dto.CatalogTerm{}, false, profileerrors.ErrDatabaseUnavailable
	}

	columns, values := "title, event_id, origin", "$1, $2::text::uuid, 'SYSTEM'"
	args := []any{term.Title, term.EventID}
	if kind == dto.CatalogTags {
		columns += ", type"
		values += ", $3"
		args = append(args, term.TagType)
	}
	insert := "INSERT INTO " + table + " AS term (" + columns + ") VALUES (" + values + ")" +
		" ON CONFLICT DO NOTHING RETURNING " + catalogColumns(kind)
	var result dto.CatalogTerm
	err = r.db.Pool().QueryRow(ctx, insert, args...).
		Scan(&result.ID, &result.Title, &result.Scope, &result.EventID, &result.Origin, &result.TagType)
	if err == nil {
		return result, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return dto.CatalogTerm{}, false, fmt.Errorf("create %s catalog term: %w", kind, err)
	}

	// A separate statement can see the row inserted by a concurrent request.
	selectExisting := "SELECT " + catalogColumns(kind) + " FROM " + table + ` term
		WHERE term.event_id IS NOT DISTINCT FROM $2::text::uuid
		  AND lower(btrim(term.title)) = lower(btrim($1::text))`
	if kind == dto.CatalogTags {
		selectExisting += " AND term.type = $3"
	}
	err = r.db.Pool().QueryRow(ctx, selectExisting, args...).
		Scan(&result.ID, &result.Title, &result.Scope, &result.EventID, &result.Origin, &result.TagType)
	if err != nil {
		return dto.CatalogTerm{}, false, fmt.Errorf("read existing %s catalog term: %w", kind, err)
	}
	return result, false, nil
}

// GetCatalogTerms resolves stored IDs in their original order.
func (r *PostgresRepository) GetCatalogTerms(ctx context.Context, kind dto.CatalogKind, ids []string) ([]dto.CatalogTerm, error) {
	table, err := catalogTable(kind)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []dto.CatalogTerm{}, nil
	}
	if r.db == nil {
		return nil, profileerrors.ErrDatabaseUnavailable
	}

	query := "SELECT " + catalogColumns(kind) + `
		FROM unnest($1::text[]) WITH ORDINALITY AS requested(id, position)
		JOIN ` + table + ` term ON term.id = requested.id::uuid
		ORDER BY requested.position`
	rows, err := r.db.Pool().Query(ctx, query, ids)
	if err == nil {
		var terms []dto.CatalogTerm
		terms, err = pgx.CollectRows(rows, pgx.RowToStructByName[dto.CatalogTerm])
		if err == nil {
			return terms, nil
		}
	}
	return nil, fmt.Errorf("get %s catalog terms: %w", kind, err)
}
