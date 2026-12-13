package repo

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
)

const catalogCursorSize = 24 // 16 bytes for the UUID and 8 for the filters.

func catalogFilterKey(kind dto.CatalogKind, query dto.CatalogQuery) [8]byte {
	return cursorFilterKey(string(kind), query.Query, strings.ToLower(query.EventID), string(query.TagType))
}

func cursorFilterKey(parts ...string) [8]byte {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return [8]byte(sum[:8])
}

func encodeCatalogCursor(id pgtype.UUID, filter [8]byte) string {
	var data [catalogCursorSize]byte
	copy(data[:16], id.Bytes[:])
	copy(data[16:], filter[:])
	return base64.RawURLEncoding.EncodeToString(data[:])
}

func decodeCatalogCursor(cursor string, filter [8]byte) (pgtype.UUID, error) {
	if len(cursor) != base64.RawURLEncoding.EncodedLen(catalogCursorSize) {
		return pgtype.UUID{}, profileerrors.ErrInvalidCatalogInput
	}
	data, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil || [8]byte(data[16:]) != filter {
		return pgtype.UUID{}, profileerrors.ErrInvalidCatalogInput
	}
	id := pgtype.UUID{Valid: true}
	copy(id.Bytes[:], data[:16])
	return id, nil
}
