package repo

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

var tagSearchLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// SearchTags ranks exact, prefix, substring, and trigram matches in that order.
// The service validates and normalizes query parameters before calling it.
func (r *PostgresRepository) SearchTags(ctx context.Context, query dto.CatalogQuery) (dto.CatalogPage, error) {
	filter := tagSearchFilterKey(query)
	var after tagSearchPosition
	if query.Cursor != "" {
		var err error
		after, err = decodeTagSearchPosition(query.Cursor, filter)
		if err != nil {
			return dto.CatalogPage{}, err
		}
	}
	if r.db == nil {
		return dto.CatalogPage{}, profileerrors.ErrDatabaseUnavailable
	}

	sql := `WITH search AS (
			SELECT lower($1::text) AS needle, lower($8::text) AS pattern, char_length($1::text) >= 4 AS allow_trigram
		), ranked AS (
			SELECT tag.*, CASE
				WHEN search.needle = '' OR lower(tag.title) = search.needle THEN 0
				WHEN starts_with(lower(tag.title), search.needle) THEN 1
				WHEN strpos(lower(tag.title), search.needle) > 0 THEN 2
				ELSE 3
			END AS match_rank,
			CASE WHEN search.allow_trigram
				THEN -round(similarity(lower(tag.title), search.needle) * 1000000)::integer
				ELSE 0
			END AS sort_score
			FROM tags tag CROSS JOIN search
			WHERE (tag.event_id IS NULL OR tag.event_id = NULLIF($2::text, '')::uuid)
			  AND ($3::text = '' OR tag.type = $3)
			  AND (lower(tag.title) LIKE search.pattern
			       OR (search.allow_trigram AND lower(tag.title) % search.needle))
		)
		SELECT ` + catalogColumns(dto.CatalogTags) + `, match_rank, sort_score, term.id
		FROM ranked term
		WHERE ($6::uuid IS NULL OR (match_rank, sort_score, term.id) > ($4::integer, $5::integer, $6::uuid))
		ORDER BY match_rank, sort_score, term.id
		LIMIT $7`
	pattern := "%" + tagSearchLikeEscaper.Replace(query.Query) + "%"
	rows, err := r.db.Pool().Query(ctx, sql, query.Query, query.EventID, query.TagType, after.rank, after.score, after.id, query.Limit+1, pattern)
	if err != nil {
		return dto.CatalogPage{}, fmt.Errorf("search tags: %w", err)
	}
	defer rows.Close()
	page := dto.CatalogPage{Items: make([]dto.CatalogTerm, 0, query.Limit)}
	var last tagSearchPosition
	for rows.Next() {
		if len(page.Items) == query.Limit {
			cursor := last.encode(filter)
			page.NextCursor = &cursor
			break
		}
		var term dto.CatalogTerm
		if err := rows.Scan(&term.ID, &term.Title, &term.Scope, &term.EventID, &term.Origin, &term.TagType,
			&last.rank, &last.score, &last.id); err != nil {
			return dto.CatalogPage{}, fmt.Errorf("read tag search result: %w", err)
		}
		page.Items = append(page.Items, term)
	}
	if err := rows.Err(); err != nil {
		return dto.CatalogPage{}, fmt.Errorf("read tag search results: %w", err)
	}
	return page, nil
}

const tagSearchCursorSize = 29 // 1 byte for rank, 4 for score, 16 for UUID, 8 for filters.

func tagSearchFilterKey(query dto.CatalogQuery) [8]byte {
	sum := sha256.Sum256([]byte(query.Query + "\x00" + query.EventID + "\x00" + string(query.TagType)))
	return [8]byte(sum[:8])
}

type tagSearchPosition struct {
	rank  int32
	score int32
	id    pgtype.UUID
}

func (position tagSearchPosition) encode(filter [8]byte) string {
	var data [tagSearchCursorSize]byte
	data[0] = byte(position.rank)
	binary.BigEndian.PutUint32(data[1:5], uint32(position.score))
	copy(data[5:21], position.id.Bytes[:])
	copy(data[21:], filter[:])
	return base64.RawURLEncoding.EncodeToString(data[:])
}

func decodeTagSearchPosition(cursor string, filter [8]byte) (tagSearchPosition, error) {
	if len(cursor) != base64.RawURLEncoding.EncodedLen(tagSearchCursorSize) {
		return tagSearchPosition{}, profileerrors.ErrInvalidCatalogInput
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil || [8]byte(data[21:]) != filter {
		return tagSearchPosition{}, profileerrors.ErrInvalidCatalogInput
	}
	position := tagSearchPosition{
		rank:  int32(data[0]),
		score: int32(binary.BigEndian.Uint32(data[1:5])),
		id:    pgtype.UUID{Valid: true},
	}
	if position.rank > 3 || position.score < -1000000 || position.score > 0 {
		return tagSearchPosition{}, profileerrors.ErrInvalidCatalogInput
	}
	copy(position.id.Bytes[:], data[5:21])
	return position, nil
}
