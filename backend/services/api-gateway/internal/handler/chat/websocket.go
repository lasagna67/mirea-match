package chat

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpresponse"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
)

const maxChatSocketMessageBytes = 64 << 10

func (h Handler) connectWebSocket(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		httpresponse.Unauthorized(w, r)
		return
	}
	if !h.allowsWebSocketOrigin(r) {
		httpresponse.Forbidden(w, r)
		return
	}
	if !validWebSocketUpgrade(w, r) {
		return
	}
	if h.streamClient == nil || !httpinput.IsUUID(userID) {
		httpresponse.Unavailable(w, r)
		return
	}

	ctx, cancel := context.WithCancel(chatUserContext(r.Context(), userID))
	defer cancel()
	// Limit only the time to open the stream. The stream lives as long as the socket.
	timer := time.AfterFunc(chatRPCTimeout, cancel)
	defer timer.Stop()
	stream, err := h.streamClient.Connect(ctx)
	if err != nil {
		httpresponse.Unavailable(w, r)
		return
	}
	headers, err := stream.Header()
	if !timer.Stop() || err != nil || headers == nil {
		httpresponse.Unavailable(w, r)
		return
	}

	upgrader := websocket.Upgrader{
		HandshakeTimeout: chatRPCTimeout,
		CheckOrigin:      h.allowsWebSocketOrigin,
		Error: func(w http.ResponseWriter, r *http.Request, status int, _ error) {
			switch status {
			case http.StatusForbidden:
				httpresponse.Forbidden(w, r)
			case http.StatusInternalServerError:
				httpresponse.Unavailable(w, r)
			default:
				httpresponse.BadRequest(w, r, "Некорректный WebSocket Upgrade.")
			}
		},
	}
	conn, err := upgrader.Upgrade(w, r, w.Header().Clone())
	if err != nil {
		return
	}
	bridgeChatSocket(ctx, cancel, conn, stream, requestid.FromContext(ctx))
}

func (h Handler) allowsWebSocketOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	return len(origins) == 1 && origins[0] != "" && origins[0] != "null" && slices.Contains(h.AllowedOrigins, origins[0])
}

func validWebSocketUpgrade(w http.ResponseWriter, r *http.Request) bool {
	upgrade := r.Header.Values("Upgrade")
	if r.Method != http.MethodGet || r.ProtoMajor != 1 || r.ProtoMinor != 1 ||
		!websocket.IsWebSocketUpgrade(r) || len(upgrade) != 1 || !strings.EqualFold(upgrade[0], "websocket") {
		httpresponse.BadRequest(w, r, "Требуется HTTP/1.1 WebSocket Upgrade.")
		return false
	}
	version := r.Header.Values("Sec-WebSocket-Version")
	if len(version) != 1 || version[0] != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		httpresponse.BadRequest(w, r, "Поддерживается WebSocket версии 13.")
		return false
	}
	key := r.Header.Values("Sec-WebSocket-Key")
	if len(key) == 1 {
		decoded, err := base64.StdEncoding.Strict().DecodeString(key[0])
		if err == nil && len(decoded) == 16 {
			return true
		}
	}
	httpresponse.BadRequest(w, r, "Некорректный Sec-WebSocket-Key.")
	return false
}

func bridgeChatSocket(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, stream chatv1.ChatService_ConnectClient, diagnosticID string) {
	defer conn.Close()
	var writeMu sync.Mutex
	// Chat events and local command errors share Gorilla's single writer.
	writeEvent := func(event socketEvent) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		if err := conn.SetWriteDeadline(time.Now().Add(chatRPCTimeout)); err != nil {
			return err
		}
		return conn.WriteJSON(event)
	}
	received := make(chan struct{})
	go func() {
		defer close(received)
		defer cancel()
		defer func() { _ = conn.NetConn().SetReadDeadline(time.Now()) }()
		for {
			response, err := stream.Recv()
			if err == nil {
				event, ok := eventFromChat(response, diagnosticID)
				if ok {
					if writeEvent(event) != nil {
						return
					}
					continue
				}
			}
			if ctx.Err() == nil {
				_ = writeEvent(socketError("", diagnosticID, "SERVICE_UNAVAILABLE", "Соединение с чатом прервано.", nil))
			}
			return
		}
	}()
	forwardChatCommands(conn, stream, cancel, diagnosticID, writeEvent)
	cancel()
	<-received
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(chatRPCTimeout))
}

func forwardChatCommands(conn *websocket.Conn, stream chatv1.ChatService_ConnectClient, cancel context.CancelFunc, diagnosticID string, writeEvent func(socketEvent) error) {
	for {
		kind, reader, err := conn.NextReader()
		if err != nil {
			return
		}
		data, err := io.ReadAll(io.LimitReader(reader, maxChatSocketMessageBytes+1))
		if err != nil {
			return
		}
		if len(data) > maxChatSocketMessageBytes {
			_ = writeEvent(socketError("", diagnosticID, "BAD_REQUEST", "Слишком большое сообщение WebSocket.", nil))
			return
		}
		if kind != websocket.TextMessage {
			data = nil
		}
		requestID, command := decodeChatCommand(data)
		if command == nil {
			if writeEvent(socketError(requestID, diagnosticID, "BAD_REQUEST", "Некорректная команда чата.", nil)) != nil {
				return
			}
			continue
		}
		// A stalled gRPC send must release the socket reader so the bridge can close.
		timer := time.AfterFunc(chatRPCTimeout, cancel)
		err = stream.Send(command)
		if !timer.Stop() {
			_ = writeEvent(socketError(requestID, diagnosticID, "SERVICE_UNAVAILABLE", "Чат не принял команду вовремя.", nil))
			return
		}
		if err != nil {
			// Recv reports the terminal gRPC status, including when Send returns EOF.
			<-stream.Context().Done()
			return
		}
	}
}
