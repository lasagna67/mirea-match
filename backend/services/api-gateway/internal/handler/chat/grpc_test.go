package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	chatv1 "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/handler/profile"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/httpinput"
	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type dialogClient struct {
	chatv1.ChatServiceClient
	item *chatv1.ChatDetails
	list *chatv1.ListChatsRequest
	get  *chatv1.GetChatRequest
}

func (c *dialogClient) ListChats(_ context.Context, req *chatv1.ListChatsRequest, _ ...grpc.CallOption) (*chatv1.ListChatsResponse, error) {
	c.list = req
	next := "next"
	return &chatv1.ListChatsResponse{Items: []*chatv1.ChatDetails{c.item}, NextCursor: &next}, nil
}

func (c *dialogClient) GetChat(_ context.Context, req *chatv1.GetChatRequest, _ ...grpc.CallOption) (*chatv1.GetChatResponse, error) {
	c.get = req
	return &chatv1.GetChatResponse{Chat: c.item}, nil
}

type lookupProfile func(context.Context, string, string) (profile.PublicProfile, error)

func (lookup lookupProfile) GetPublicProfile(ctx context.Context, viewer, user string) (profile.PublicProfile, error) {
	return lookup(ctx, viewer, user)
}

func TestGRPCDialogs(t *testing.T) {
	const viewer = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const peer = "86241c13-8213-4477-bc3b-52145d026e82"
	const id = "16d9d59d-b262-4aaa-8256-012f477cf109"
	at := timestamppb.New(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	client := &dialogClient{item: &chatv1.ChatDetails{
		ChatId: id, MemberIds: []string{peer, viewer}, CreatedAt: at,
		Participant: &chatv1.ChatParticipant{UserId: peer, DisplayName: "Anna"},
		LastMessage: &chatv1.ChatMessagePreview{
			MessageId: "7f4e3e1a-e2ec-4ec3-8ac1-a8fc55ce8254", SenderId: peer,
			Text: strings.Repeat("я", 300), CreatedAt: at,
		},
	}}
	var profileErr error
	backend := NewGRPCHandler(client, lookupProfile(func(_ context.Context, gotViewer, gotPeer string) (profile.PublicProfile, error) {
		if client.get == nil {
			t.Fatal("list must use the batched participant")
		}
		if gotViewer != viewer || gotPeer != peer {
			t.Fatalf("Profile called with viewer %q and peer %q", gotViewer, gotPeer)
		}
		return profile.PublicProfile{UserID: peer, DisplayName: "Anna"}, profileErr
	})).Backend

	page, err := backend.ListChats(t.Context(), viewer, ListQuery{
		Search: "ann", Pagination: httpinput.Pagination{Cursor: "prev", Limit: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if client.list.GetQ() != "ann" || client.list.GetCursor() != "prev" || client.list.GetLimit() != 5 || page.NextCursor == nil || *page.NextCursor != "next" || len(page.Items) != 1 {
		t.Fatalf("unexpected request or page: %v, %+v", client.list, page)
	}
	item, ok := page.Items[0].ForResponse()
	if !ok || item.Participant.DisplayName != "Anna" || item.LastMessage.Text != strings.Repeat("я", 250) {
		t.Fatalf("unexpected dialog: %+v", page.Items[0])
	}

	profileErr = status.Error(codes.NotFound, "profile hidden")
	item, err = backend.GetChat(t.Context(), viewer, id)
	if err != nil {
		t.Fatal(err)
	}
	if client.get.GetChatId() != id || item.Participant.UserID != peer || item.Participant.DisplayName != "Пользователь" {
		t.Fatalf("unexpected request or dialog: %v, %+v", client.get, item)
	}
}

func TestDialogResponse(t *testing.T) {
	const viewer = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const peer = "86241c13-8213-4477-bc3b-52145d026e82"
	const chatID = "16d9d59d-b262-4aaa-8256-012f477cf109"
	const readID = "7f4e3e1a-e2ec-4ec3-8ac1-a8fc55ce8254"
	matchID := "78823658-a9dd-4f75-b38a-a4309ec0116a"
	invalidID := "not-a-uuid"
	client := &dialogClient{item: &chatv1.ChatDetails{
		ChatId: chatID, MemberIds: []string{viewer, peer}, CreatedAt: timestamppb.Now(),
	}}
	profiles := lookupProfile(func(context.Context, string, string) (profile.PublicProfile, error) {
		return profile.PublicProfile{UserID: peer, DisplayName: "Анна"}, nil
	})
	mux := http.NewServeMux()
	NewGRPCHandler(client, profiles).RegisterRoutes(mux)
	handler := middleware.RequireSession(func(context.Context, string) (middleware.Session, error) {
		return middleware.Session{UserID: viewer}, nil
	}, mux)

	for _, tt := range []struct {
		name   string
		id     *string
		status int
		want   string
	}{
		{"matched", &matchID, http.StatusOK, `"78823658-a9dd-4f75-b38a-a4309ec0116a"`},
		{"without match", nil, http.StatusOK, "null"},
		{"invalid match", &invalidID, http.StatusServiceUnavailable, ""},
	} {
		for _, path := range []string{"/api/v1/chats", "/api/v1/chats/" + chatID} {
			t.Run(tt.name+" "+path, func(t *testing.T) {
				client.item.MatchId = tt.id
				client.item.UnreadCount, client.item.PeerLastReadMessageId = 0, nil
				wantUnread, wantReadID := "0", "null"
				if tt.id != nil {
					client.item.UnreadCount, client.item.PeerLastReadMessageId = 2, new(readID)
					wantUnread, wantReadID = "2", `"`+readID+`"`
				}
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.AddCookie(&http.Cookie{Name: middleware.AccessCookieName, Value: "test-session"})
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if res.Code != tt.status {
					t.Fatalf("status = %d, want %d, body = %s", res.Code, tt.status, res.Body)
				}
				if tt.status != http.StatusOK {
					return
				}
				type dialogJSON struct {
					MatchID               json.RawMessage `json:"matchId"`
					UnreadCount           json.RawMessage `json:"unreadCount"`
					PeerLastReadMessageID json.RawMessage `json:"peerLastReadMessageId"`
				}
				var body struct {
					dialogJSON
					Items []dialogJSON `json:"items"`
				}
				if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				got := body.dialogJSON
				if path == "/api/v1/chats" {
					if len(body.Items) != 1 {
						t.Fatalf("expected one chat, body = %s", res.Body)
					}
					got = body.Items[0]
				}
				if string(got.MatchID) != tt.want || string(got.UnreadCount) != wantUnread || string(got.PeerLastReadMessageID) != wantReadID {
					t.Fatalf("unexpected chat: %s", res.Body)
				}
			})
		}
	}
}

type messageClient struct {
	chatv1.ChatServiceClient
	request *chatv1.ListChatMessagesRequest
	userIDs []string
	reply   *chatv1.ListChatMessagesResponse
}

func (c *messageClient) ListChatMessages(ctx context.Context, req *chatv1.ListChatMessagesRequest, _ ...grpc.CallOption) (*chatv1.ListChatMessagesResponse, error) {
	c.request = req
	md, _ := metadata.FromOutgoingContext(ctx)
	c.userIDs = md.Get("x-user-id")
	return c.reply, nil
}

func TestGRPCListMessages(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	next, replyID := "next", "reply"
	client := &messageClient{reply: &chatv1.ListChatMessagesResponse{
		Items:      []*chatv1.Message{{MessageId: "message", ChatId: "chat", SenderId: "sender", Text: "hello", ClientMessageId: "client", ReplyToId: &replyID, CreatedAt: timestamppb.New(now)}},
		NextCursor: &next, SyncCursor: "sync",
	}}
	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-user-id", "untrusted"))
	page, err := (grpcBackend{client: client}).ListMessages(ctx, "viewer", "chat", MessageQuery{Before: "before", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(client.userIDs) != 1 || client.userIDs[0] != "viewer" || client.request.GetChatId() != "chat" || client.request.GetBefore() != "before" || client.request.GetLimit() != 5 {
		t.Fatalf("unexpected metadata or request: %v, %v", client.userIDs, client.request)
	}
	if len(page.Items) != 1 || page.Items[0].SenderUserID != "sender" || page.Items[0].ClientMessageID != "client" || page.Items[0].ReplyToID == nil || *page.Items[0].ReplyToID != replyID || !page.Items[0].SentAt.Equal(now) || page.NextCursor == nil || *page.NextCursor != next || page.SyncCursor != "sync" {
		t.Fatalf("unexpected page: %+v", page)
	}
	client.reply.Items[0].CreatedAt = nil
	if _, err := (grpcBackend{client: client}).ListMessages(ctx, "viewer", "chat", MessageQuery{}); err == nil {
		t.Fatal("expected an error for a missing timestamp")
	}
}
