package chat

import (
	"context"
	"net/http"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
)

type ReadCursorBackend interface {
	// UpdateReadCursor returns the stored cursor, which can only advance.
	UpdateReadCursor(ctx context.Context, userID, chatID, lastReadMessageID string) (ReadCursor, error)
}

type ReadCursor struct {
	LastReadMessageID string    `json:"lastReadMessageId"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

func (h Handler) updateReadCursor(w http.ResponseWriter, r *http.Request) {
	chatID := r.PathValue("chatId")
	if !httpinput.IsUUID(chatID) {
		httpresponse.BadRequest(w, r, "Некорректный chatId.")
		return
	}
	var input struct {
		MessageID *string `json:"lastReadMessageId"`
	}
	fields, err := httpinput.DecodeObject(w, r, 16*1024, &input)
	if err != nil {
		httpresponse.BadRequest(w, r, err.Error())
		return
	}
	if len(fields) != 1 || fields["lastReadMessageId"] == nil || input.MessageID == nil {
		httpresponse.BadRequest(w, r, "Требуется единственное строковое поле lastReadMessageId.")
		return
	}
	if !httpinput.IsUUID(*input.MessageID) {
		httpresponse.ValidationError(w, r, "lastReadMessageId")
		return
	}
	cursor, err := h.ReadReceipts.UpdateReadCursor(r.Context(), middleware.UserID(r.Context()), chatID, *input.MessageID)
	if err != nil {
		httpresponse.RPCError(w, r, err, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
			http.StatusNotFound, http.StatusUnprocessableEntity)
		return
	}
	if !httpinput.IsUUID(cursor.LastReadMessageID) || cursor.UpdatedAt.IsZero() {
		httpresponse.Unavailable(w, r)
		return
	}
	cursor.UpdatedAt = cursor.UpdatedAt.UTC()
	httpresponse.JSON(w, http.StatusOK, cursor)
}
