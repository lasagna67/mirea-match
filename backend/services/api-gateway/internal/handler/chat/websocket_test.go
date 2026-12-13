package chat

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	socketTestUser   = "d48b72dd-f191-4d2a-abb8-13213955e996"
	socketTestChat   = "16d9d59d-b262-4aaa-8256-012f477cf109"
	socketTestOrigin = "https://matcher.example.org"
	socketTestPath   = "/api/v1/ws/chat"
)

func TestChatWebSocketHandshake(t *testing.T) {
	client := socketTestClient(t, &socketChatServer{unavailable: true})
	handler := socketTestHandler(client)
	for _, tt := range []struct {
		name, cookie, origin, connection, version, key string
		want                                           int
	}{
		{"no session", "", socketTestOrigin, "Upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 401},
		{"expired session", "expired", socketTestOrigin, "Upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 401},
		{"cross-origin", "session", "https://another.example.org", "Upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 403},
		{"missing origin", "session", "", "Upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 403},
		{"invalid upgrade token", "session", socketTestOrigin, "x-upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 400},
		{"invalid key", "session", socketTestOrigin, "Upgrade", "13", "abcd", 400},
		{"unsupported version", "session", socketTestOrigin, "Upgrade", "12", "dGhlIHNhbXBsZSBub25jZQ==", 400},
		{"Chat unavailable", "session", socketTestOrigin, "keep-alive, Upgrade", "13", "dGhlIHNhbXBsZSBub25jZQ==", 503},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, socketTestPath, nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Connection", tt.connection)
			req.Header.Set("Upgrade", "websocket")
			req.Header.Set("Sec-WebSocket-Version", tt.version)
			req.Header.Set("Sec-WebSocket-Key", tt.key)
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: tt.cookie})
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tt.want || res.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("HTTP %d, want %d with JSON: %s", res.Code, tt.want, res.Body)
			}
			if tt.version == "12" && res.Header().Get("Sec-WebSocket-Version") != "13" {
				t.Fatalf("unsupported version response = %v", res.Header())
			}
		})
	}
}

func TestChatWebSocketOverGRPC(t *testing.T) {
	upstream := &socketChatServer{closed: make(chan struct{})}
	conn, ctx := openTestSocket(t, socketTestClient(t, upstream))

	for _, tt := range []struct {
		command, event, requestID, fields string
	}{
		{`{"type":"unknown","request_id":"bad","payload":{}}`, "error", "bad", `"code":"BAD_REQUEST"`},
		{`{"type":"typing.start","request_id":"spoof","payload":{"chatId":"` + socketTestChat + `","userId":"` + socketTestUser + `"}}`, "error", "spoof", `"code":"BAD_REQUEST"`},
		{`{"type":"message.send","request_id":"send","payload":{"chatId":"` + socketTestChat + `","client_message_id":"692eb923-518b-4b6a-9c44-71ac6727497e","text":"Привет"}}`, "message.ack", "send", `"client_message_id":"692eb923-518b-4b6a-9c44-71ac6727497e"`},
		{"", "message.new", "", `"text":"Привет"`},
		{`{"type":"message.read","request_id":"denied","payload":{"chatId":"` + socketTestChat + `","lastReadMessageId":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}}`, "error", "denied", `"code":"NOT_FOUND"`},
		{`{"type":"message.read","request_id":"read","payload":{"chatId":"` + socketTestChat + `","lastReadMessageId":"692eb923-518b-4b6a-9c44-71ac6727497e"}}`, "message.read", "", `"lastReadMessageId":"692eb923-518b-4b6a-9c44-71ac6727497e"`},
		{`{"type":"typing.start","request_id":"start","payload":{"chatId":"` + socketTestChat + `"}}`, "typing.start", "", `"userId":"` + socketTestUser + `"`},
		{`{"type":"typing.stop","request_id":"stop","payload":{"chatId":"` + socketTestChat + `"}}`, "typing.stop", "", `"userId":"` + socketTestUser + `"`},
	} {
		if tt.command != "" {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(tt.command)); err != nil {
				t.Fatal(err)
			}
		}
		kind, message, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if kind != websocket.TextMessage {
			t.Fatalf("expected a text message, got type %d", kind)
		}
		var event struct {
			Type      string          `json:"type"`
			RequestID *string         `json:"request_id"`
			Payload   json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(message, &event); err != nil {
			t.Fatal(err)
		}
		if event.Type != tt.event || !strings.Contains(string(event.Payload), tt.fields) ||
			(tt.requestID == "" && event.RequestID != nil) || (tt.requestID != "" && (event.RequestID == nil || *event.RequestID != tt.requestID)) {
			t.Fatalf("unexpected response to %s: %s", tt.command, message)
		}
		if event.Type == "error" && !strings.Contains(string(event.Payload), `"requestId":"`) {
			t.Fatalf("missing diagnostic request ID: %s", message)
		}
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-upstream.closed:
	case <-ctx.Done():
		t.Fatal("closing the WebSocket did not close the Chat stream")
	}
}

func TestChatLifecycleEventPayload(t *testing.T) {
	notice := &chatv1.ChatLifecycleNotification{ChatId: socketTestChat}
	for _, tt := range []struct {
		kind     string
		response *chatv1.ConnectResponse
	}{
		{"chat.created", &chatv1.ConnectResponse{Event: &chatv1.ConnectResponse_ChatCreated{ChatCreated: notice}}},
		{"chat.deleted", &chatv1.ConnectResponse{Event: &chatv1.ConnectResponse_ChatDeleted{ChatDeleted: notice}}},
	} {
		t.Run(tt.kind, func(t *testing.T) {
			event, ok := eventFromChat(tt.response, "")
			data, err := json.Marshal(event)
			want := `{"type":"` + tt.kind + `","payload":{"chatId":"` + socketTestChat + `"}}`
			if !ok || err != nil || string(data) != want {
				t.Fatalf("event = %s, error = %v, want %s", data, err, want)
			}
		})
	}
}

func TestChatWebSocketClosesWhenChatStops(t *testing.T) {
	client := socketTestClient(t, &socketChatServer{closed: make(chan struct{})})
	conn, _ := openTestSocket(t, client)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"typing.start","request_id":"disconnect","payload":{"chatId":"`+socketTestChat+`"}}`)); err != nil {
		t.Fatal(err)
	}
	_, message, err := conn.ReadMessage()
	if err != nil || !strings.Contains(string(message), `"type":"error"`) || !strings.Contains(string(message), `"code":"SERVICE_UNAVAILABLE"`) {
		t.Fatalf("terminal event = %s, error = %v", message, err)
	}
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
		t.Fatalf("expected the socket to close, got %v", err)
	}
}

func TestChatWebSocketBoundsStalledSend(t *testing.T) {
	conn, _ := openTestSocket(t, stalledSocketClient{})
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"typing.start","request_id":"stalled","payload":{"chatId":"`+socketTestChat+`"}}`)); err != nil {
		t.Fatal(err)
	}
	_, message, err := conn.ReadMessage()
	if err != nil || !strings.Contains(string(message), `"request_id":"stalled"`) || !strings.Contains(string(message), `"code":"SERVICE_UNAVAILABLE"`) {
		t.Fatalf("send timeout event = %s, error = %v", message, err)
	}
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
		t.Fatalf("expected the socket to close, got %v", err)
	}
}

func TestChatWebSocketLimitsWholeMessage(t *testing.T) {
	conn, _ := openTestSocket(t, stalledSocketClient{})
	if err := conn.WriteMessage(websocket.TextMessage, []byte(strings.Repeat("a", maxChatSocketMessageBytes+1))); err != nil {
		t.Fatal(err)
	}
	_, message, err := conn.ReadMessage()
	if err != nil || !strings.Contains(string(message), `"code":"BAD_REQUEST"`) {
		t.Fatalf("oversized message event = %s, error = %v", message, err)
	}
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
		t.Fatalf("expected the socket to close, got %v", err)
	}
}

func openTestSocket(t *testing.T, client chatv1.ChatServiceClient) (*websocket.Conn, context.Context) {
	t.Helper()
	handler := socketTestHandler(client)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Proxies can split the list of Connection tokens into repeated fields.
		forwarded := r.Clone(r.Context())
		forwarded.Header["Connection"] = []string{"keep-alive", r.Header.Get("Connection")}
		handler.ServeHTTP(w, forwarded)
	}))
	t.Cleanup(server.Close)
	header := http.Header{}
	header.Set("Origin", socketTestOrigin)
	header.Set("Cookie", middleware.AccessCookieName+"=session")
	header.Set("X-User-Id", "spoofed")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	// The small client buffer splits commands into multiple WebSocket frames.
	dialer := websocket.Dialer{WriteBufferSize: 64}
	conn, response, err := dialer.DialContext(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+socketTestPath, header)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if response.StatusCode != http.StatusSwitchingProtocols || response.Header.Get("X-Request-ID") == "" {
		t.Fatalf("unexpected handshake response: %s %v", response.Status, response.Header)
	}
	deadline, _ := ctx.Deadline()
	if err := conn.NetConn().SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	return conn, ctx
}

func socketTestHandler(client chatv1.ChatServiceClient) http.Handler {
	mux := http.NewServeMux()
	handler := NewGRPCHandler(client, nil)
	handler.AllowedOrigins = []string{socketTestOrigin}
	handler.RegisterRoutes(mux)
	return requestid.Assign(middleware.RequireSession(func(_ context.Context, token string) (middleware.Session, error) {
		if token != "session" {
			return middleware.Session{}, middleware.ErrInvalidSession
		}
		return middleware.Session{UserID: socketTestUser}, nil
	}, mux))
}

func socketTestClient(t *testing.T, upstream *socketChatServer) chatv1.ChatServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	chatv1.RegisterChatServiceServer(server, upstream)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///chat-websocket-test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return chatv1.NewChatServiceClient(conn)
}

type stalledSocketClient struct{ chatv1.ChatServiceClient }

func (stalledSocketClient) Connect(ctx context.Context, _ ...grpc.CallOption) (chatv1.ChatService_ConnectClient, error) {
	return stalledSocketStream{ctx: ctx}, nil
}

type stalledSocketStream struct {
	chatv1.ChatService_ConnectClient
	ctx context.Context
}

func (s stalledSocketStream) Header() (metadata.MD, error) { return metadata.MD{}, nil }
func (s stalledSocketStream) Context() context.Context     { return s.ctx }

func (s stalledSocketStream) Send(*chatv1.ConnectRequest) error {
	<-s.ctx.Done()
	return s.ctx.Err()
}

func (s stalledSocketStream) Recv() (*chatv1.ConnectResponse, error) {
	<-s.ctx.Done()
	return nil, s.ctx.Err()
}

type socketChatServer struct {
	chatv1.UnimplementedChatServiceServer
	unavailable bool
	closed      chan struct{}
}

func (s *socketChatServer) Connect(stream chatv1.ChatService_ConnectServer) error {
	if s.unavailable {
		return status.Error(codes.Unavailable, "Chat unavailable")
	}
	defer close(s.closed)
	ids := metadata.ValueFromIncomingContext(stream.Context(), "x-user-id")
	if len(ids) != 1 || ids[0] != socketTestUser {
		return status.Error(codes.Unauthenticated, "identity did not come from verified session")
	}
	if err := stream.SendHeader(metadata.Pairs("test-chat", "ready")); err != nil {
		return err
	}
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if req.GetRequestId() == "disconnect" {
			return status.Error(codes.Unavailable, "Chat stopped")
		}
		response := &chatv1.ConnectResponse{}
		switch event := req.GetEvent().(type) {
		case *chatv1.ConnectRequest_SendMessage:
			response.RequestId = &req.RequestId
			response.Event = &chatv1.ConnectResponse_MessageAck{MessageAck: &chatv1.Message{
				MessageId: "32b240ae-3c83-4d5e-a9a8-e18a1c906657", ChatId: event.SendMessage.GetChatId(),
				SenderId: socketTestUser, ClientMessageId: event.SendMessage.GetClientMessageId(),
				Text: event.SendMessage.GetText(), CreatedAt: timestamppb.Now(), ReplyToId: event.SendMessage.ReplyToId,
			}}
		case *chatv1.ConnectRequest_ReadMessage:
			if event.ReadMessage.GetLastReadMessageId() == "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
				response.RequestId = &req.RequestId
				response.Event = &chatv1.ConnectResponse_Error{Error: &chatv1.EventError{Code: "NOT_FOUND", Message: "Message not found"}}
				break
			}
			response.Event = &chatv1.ConnectResponse_MessageRead{MessageRead: &chatv1.ReadNotification{
				ChatId: event.ReadMessage.GetChatId(), LastReadMessageId: event.ReadMessage.GetLastReadMessageId(), UserId: socketTestUser, UpdatedAt: timestamppb.Now(),
			}}
		case *chatv1.ConnectRequest_TypingStart:
			response.Event = &chatv1.ConnectResponse_TypingStart{TypingStart: &chatv1.TypingNotification{ChatId: event.TypingStart.GetChatId(), UserId: socketTestUser}}
		case *chatv1.ConnectRequest_TypingStop:
			response.Event = &chatv1.ConnectResponse_TypingStop{TypingStop: &chatv1.TypingNotification{ChatId: event.TypingStop.GetChatId(), UserId: socketTestUser}}
		default:
			return status.Error(codes.Internal, "unexpected event")
		}
		if err := stream.Send(response); err != nil {
			return err
		}
		if ack := response.GetMessageAck(); ack != nil {
			if err := stream.Send(&chatv1.ConnectResponse{Event: &chatv1.ConnectResponse_MessageNew{MessageNew: ack}}); err != nil {
				return err
			}
		}
	}
}
