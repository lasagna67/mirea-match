package repo_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/dto"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestChatRepository(t *testing.T) {
	dsn := os.Getenv("CHAT_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set CHAT_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid Chat test DSN")
	}
	schema := pgx.Identifier{"chat_test_" + strings.ToLower(rand.Text())}.Sanitize()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	ctx := t.Context()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	}()
	migrations, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) == 0 {
		t.Fatal("no Chat migrations found")
	}
	for _, path := range migrations {
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(migration), "-- +goose Down")
		if _, err := pool.Exec(ctx, up, pgx.QueryExecModeSimpleProtocol); err != nil {
			t.Fatalf("apply migration %s: %v", path, err)
		}
	}

	const sender = "d48b72dd-f191-4d2a-abb8-13213955e996"
	const otherUser = "16d9d59d-b262-4aaa-8256-012f477cf109"
	store := repo.NewRepository(pool)
	if _, _, err := store.CreateChat(ctx, sender, "invalid-uuid", dto.ChatTypeDirect, nil, nil); err == nil {
		t.Fatal("expected invalid member to fail chat creation")
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM chats").Scan(&count); err != nil || count != 0 {
		t.Fatalf("chats after failed creation = %d, error = %v", count, err)
	}
	if _, _, err := store.CreateChat(ctx, sender, otherUser, dto.ChatType("INVALID"), nil, nil); err == nil {
		t.Fatal("expected PostgreSQL to reject an invalid chat type")
	}
	groupID, created, err := store.CreateChat(ctx, sender, otherUser, dto.ChatTypeGroup, nil, nil)
	if err != nil || !created || groupID == "" {
		t.Fatalf("create group = %q, created = %t, error = %v", groupID, created, err)
	}
	matchID := "30acdbfb-d816-43c7-8baa-ed3e75a573f4"
	id, created, err := store.CreateChat(ctx, otherUser, sender, dto.ChatTypeDirect, &matchID, nil)
	if err != nil || !created || id == groupID {
		t.Fatalf("create direct next to group = %q, created = %t, error = %v", id, created, err)
	}
	chat, err := store.GetChat(ctx, sender, id)
	if err != nil || chat.ID == "" || chat.CreatedAt.IsZero() {
		t.Fatalf("create chat = %+v, error = %v", chat, err)
	}
	if chat.MatchID == nil || *chat.MatchID != matchID {
		t.Fatalf("chat = %+v, want match ID %s", chat, matchID)
	}
	eventID := "692eb923-518b-4b6a-9c44-71ac6727497e"
	eventChat, created, err := service.NewDialogs(store, nil, nil).CreateChat(ctx, dto.CreateChatInput{
		UserID: sender, FirstUserID: sender, SecondUserID: otherUser,
		Type: dto.ChatTypeDirect, EventID: &eventID,
	})
	if err != nil || created || eventChat.ID != id || eventChat.EventID == nil || *eventChat.EventID != eventID ||
		eventChat.MatchID == nil || *eventChat.MatchID != matchID {
		t.Fatalf("attach event to an existing dialog: chat = %+v, created = %t, error = %v", eventChat, created, err)
	}

	input := dto.Message{
		ChatID: chat.ID, SenderID: sender,
		ClientMessageID: "cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc90", Text: "hello",
	}
	saved, created, err := store.SaveMessage(ctx, input)
	if err != nil || !created || saved.ID == "" || saved.CreatedAt.IsZero() || saved.ReplyToID != nil {
		t.Fatalf("save message = %+v, created = %t, error = %v", saved, created, err)
	}
	replayed, created, err := store.SaveMessage(ctx, input)
	if err != nil || created || replayed != saved {
		t.Fatalf("replay = %+v, created = %t, error = %v", replayed, created, err)
	}
	input.Text = "changed"
	if _, _, err := store.SaveMessage(ctx, input); !errors.Is(err, repo.ErrMessageConflict) {
		t.Fatalf("conflicting replay error = %v", err)
	}
	input.SenderID = otherUser
	input.ReplyToID = &saved.ID
	reply, created, err := store.SaveMessage(ctx, input)
	if err != nil || !created || reply.ReplyToID == nil || *reply.ReplyToID != saved.ID {
		t.Fatalf("save reply = %+v, created = %t, error = %v", reply, created, err)
	}

	t.Run("chat pages follow latest message time", func(t *testing.T) {
		older := reply.CreatedAt.Add(-time.Hour)
		newer := reply.CreatedAt.Add(-time.Minute)
		if _, err := pool.Exec(ctx, `UPDATE chats SET created_at = CASE WHEN id = $1::uuid THEN $2::timestamptz ELSE $3::timestamptz END
			WHERE id IN ($1::uuid, $4::uuid)`, chat.ID, older, newer, groupID); err != nil {
			t.Fatal(err)
		}
		dialogs := service.NewDialogs(store, nil, testProfiles{})
		first, next, err := dialogs.ListChats(ctx, sender, "", 1, "")
		if err != nil || len(first) != 1 || first[0].ID != chat.ID || !first[0].CreatedAt.Equal(older) || next == nil {
			t.Fatalf("first chat page = %+v, next = %v, error = %v", first, next, err)
		}
		second, next, err := dialogs.ListChats(ctx, sender, *next, 1, "")
		if err != nil || len(second) != 1 || second[0].ID != groupID || next != nil {
			t.Fatalf("second chat page = %+v, next = %v, error = %v", second, next, err)
		}
	})

	t.Run("stream sends ack and delivers saved reply", func(t *testing.T) {
		testChatStream(t, store, chat.ID, sender, otherUser, saved.ID)
	})

	t.Run("match chat lookup and idempotent confirmation", func(t *testing.T) {
		found, err := store.FindMatchChat(ctx, sender, matchID)
		if err != nil || found == nil || *found != chat.ID {
			t.Fatalf("find chat by match = %v, %v", found, err)
		}
		const outsider = "00000000-0000-0000-0000-000000000075"
		if found, err := store.FindMatchChat(ctx, outsider, matchID); err != nil || found != nil {
			t.Fatalf("outsider found chat = %v, %v", found, err)
		}
		if id, created, err := store.CreateChat(ctx, sender, otherUser, dto.ChatTypeDirect, &matchID, nil); err != nil || created || id != chat.ID {
			t.Fatalf("repeat confirmation = %q, %t, %v", id, created, err)
		}
	})

	t.Run("search across profile batches", func(t *testing.T) {
		const viewer = "01234567-aaaa-4444-8888-012345678901"
		const seed = `
			WITH dialogs AS (
				INSERT INTO chats (id, type, created_at)
				SELECT md5('chat' || n)::uuid, 'DIRECT', now() - n * interval '1 minute'
				FROM generate_series(1, 103) n
			)
			INSERT INTO chat_members (chat_id, user_id)
			SELECT md5('chat' || n)::uuid, $1::text::uuid FROM generate_series(1, 103) n
			UNION ALL
			SELECT md5('chat' || n)::uuid, ('10000000-aaaa-4444-8888-' || lpad(n::text, 12, '0'))::uuid
			FROM generate_series(1, 103) n`
		if _, err := pool.Exec(ctx, seed, viewer); err != nil {
			t.Fatal(err)
		}
		var batches []int
		profiles := testProfiles{batches: &batches, names: map[string]string{
			"10000000-aaaa-4444-8888-000000000001": "Иван",
			"10000000-aaaa-4444-8888-000000000101": "Анна",
			"10000000-aaaa-4444-8888-000000000103": "Жанна",
		}}
		dialogs := service.NewDialogs(store, nil, profiles)
		normal, _, err := dialogs.ListChats(ctx, viewer, "", 20, "")
		if err != nil || len(normal) != 20 || normal[0].Participant == nil || normal[1].Participant != nil || len(batches) != 1 || batches[0] != 20 {
			t.Fatalf("ordinary page size = %d, batches = %v, error = %v", len(normal), batches, err)
		}
		batches = nil
		first, next, err := dialogs.ListChats(ctx, viewer, "", 1, "аНН")
		if err != nil || len(first) != 1 || first[0].Participant == nil || first[0].Participant.DisplayName != "Анна" ||
			next == nil || len(batches) != 2 || batches[0] != 100 || batches[1] != 3 {
			t.Fatalf("first page = %+v, batches = %v, error = %v", first, batches, err)
		}
		if _, _, err := dialogs.ListChats(ctx, viewer, *next, 1, "Иван"); !errors.Is(err, service.ErrInvalidDialogRequest) {
			t.Fatalf("changed query error = %v", err)
		}
		second, next, err := dialogs.ListChats(ctx, viewer, *next, 1, "аНН")
		if err != nil || len(second) != 1 || second[0].Participant == nil || second[0].Participant.DisplayName != "Жанна" || next != nil {
			t.Fatalf("second page = %+v, next = %v, error = %v", second, next, err)
		}
	})
}

type testProfiles struct {
	batches *[]int
	names   map[string]string
}

func (p testProfiles) VisibleProfiles(_ context.Context, _ string, ids []string) (map[string]dto.Participant, error) {
	if len(ids) > 100 {
		return nil, fmt.Errorf("profile batch too large: %d", len(ids))
	}
	if p.batches != nil {
		*p.batches = append(*p.batches, len(ids))
	}
	visible := make(map[string]dto.Participant)
	for _, id := range ids {
		if name, ok := p.names[id]; ok {
			visible[id] = dto.Participant{UserID: id, DisplayName: name}
		}
	}
	return visible, nil
}

type messagePublisherFunc func(context.Context, dto.Message) error

func (f messagePublisherFunc) Publish(ctx context.Context, message dto.Message) error {
	return f(ctx, message)
}

func testChatStream(t *testing.T, store *repo.PostgresRepository, chatID, senderID, recipientID, replyToID string) {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	published := make(chan dto.Message, 1)
	log, err := logger.NewLogger(config.Config{
		AppName: "chat-test",
		Logging: config.LoggingConfig{Level: "error", Encoding: "console"},
	})
	if err != nil {
		t.Fatal(err)
	}
	messages := service.NewMessagesWithPublisher(store, messagePublisherFunc(func(_ context.Context, message dto.Message) error {
		select {
		case published <- message:
		default:
			t.Error("too many Kafka publications")
		}
		return errors.New("test Kafka failure")
	}), log)
	sessions := hub.New()
	pb.RegisterChatServiceServer(server, handler.NewChat(sessions, messages, service.NewDialogs(store, sessions, testProfiles{})))
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()

	conn, err := grpc.NewClient("passthrough:///chat-test", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client := pb.NewChatServiceClient(conn)
	open := func(userID string) pb.ChatService_ConnectClient {
		t.Helper()
		stream, err := client.Connect(metadata.AppendToOutgoingContext(ctx, "x-user-id", userID))
		if err != nil {
			t.Fatal(err)
		}
		if headers, err := stream.Header(); err != nil || headers == nil {
			t.Fatalf("Chat stream did not send headers before commands: %v", err)
		}
		return stream
	}
	recipient := open(recipientID)
	if err := recipient.Send(&pb.ConnectRequest{RequestId: "ready"}); err != nil {
		t.Fatal(err)
	}
	if response, err := recipient.Recv(); err != nil || response.GetError().GetCode() != "BAD_REQUEST" {
		t.Fatalf("recipient registration response = %v, error = %v", response, err)
	}

	sender := open(senderID)
	request := &pb.ConnectRequest{
		RequestId: "send",
		Event: &pb.ConnectRequest_SendMessage{SendMessage: &pb.SendMessage{
			ChatId: chatID, Text: "stream reply", ReplyToId: &replyToID,
			ClientMessageId: "3868a7fb-1c96-4ca6-843c-7f6f811822a5",
		}},
	}
	if err := sender.Send(request); err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(&pb.ConnectRequest{RequestId: "retry", Event: request.Event}); err != nil {
		t.Fatal(err)
	}
	if err := sender.CloseSend(); err != nil {
		t.Fatal(err)
	}
	ack, err := sender.Recv()
	if err != nil || ack.GetRequestId() != "send" || ack.GetMessageAck().GetReplyToId() != replyToID {
		t.Fatalf("sender acknowledgement = %v, error = %v", ack, err)
	}
	if retry, err := sender.Recv(); err != nil || retry.GetRequestId() != "retry" ||
		retry.GetMessageAck().GetMessageId() != ack.GetMessageAck().GetMessageId() {
		t.Fatalf("retry acknowledgement = %v, error = %v", retry, err)
	}
	select {
	case message := <-published:
		if message.ID != ack.GetMessageAck().GetMessageId() || message.Text != request.GetSendMessage().GetText() {
			t.Fatalf("unexpected published message: %+v", message)
		}
	default:
		t.Fatal("saved message was not published")
	}
	event, err := recipient.Recv()
	if err != nil || event.GetMessageNew().GetMessageId() != ack.GetMessageAck().GetMessageId() {
		t.Fatalf("recipient event = %v, error = %v", event, err)
	}

	t.Run("read and typing events", func(t *testing.T) {
		observer := open(senderID)
		if err := observer.Send(&pb.ConnectRequest{RequestId: "ready"}); err != nil {
			t.Fatal(err)
		}
		if response, err := observer.Recv(); err != nil || response.GetError().GetCode() != "BAD_REQUEST" {
			t.Fatalf("observer registration response = %v, error = %v", response, err)
		}
		lastID := ack.GetMessageAck().GetMessageId()
		recipientCtx := metadata.AppendToOutgoingContext(ctx, "x-user-id", recipientID)
		details, err := client.GetChat(recipientCtx, &pb.GetChatRequest{ChatId: chatID})
		if err != nil || details.GetChat().GetUnreadCount() != 2 || details.GetChat().PeerLastReadMessageId != nil {
			t.Fatalf("recipient chat before reading = %v, error = %v", details, err)
		}
		read := func(id string) {
			t.Helper()
			if err := recipient.Send(&pb.ConnectRequest{
				RequestId: "read",
				Event: &pb.ConnectRequest_ReadMessage{ReadMessage: &pb.ReadMessage{
					ChatId: chatID, LastReadMessageId: id,
				}},
			}); err != nil {
				t.Fatal(err)
			}
		}
		recv := func() *pb.ConnectResponse {
			t.Helper()
			response, err := observer.Recv()
			if err != nil {
				t.Fatal(err)
			}
			return response
		}

		read("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
		if response, err := recipient.Recv(); err != nil || response.GetError().GetCode() != "NOT_FOUND" || response.GetRequestId() != "read" {
			t.Fatalf("read missing message = %v, error = %v", response, err)
		}
		read(lastID)
		notice := recv().GetMessageRead()
		if notice.GetLastReadMessageId() != lastID || notice.GetChatId() != chatID ||
			notice.GetUserId() != recipientID || notice.GetUpdatedAt() == nil {
			t.Fatalf("unexpected read notification: %v", notice)
		}
		details, err = client.GetChat(recipientCtx, &pb.GetChatRequest{ChatId: chatID})
		if err != nil || details.GetChat().GetUnreadCount() != 0 {
			t.Fatalf("recipient chat after reading = %v, error = %v", details, err)
		}

		read(lastID)
		read(replyToID)
		if err := recipient.Send(&pb.ConnectRequest{
			RequestId: "typing-start",
			Event:     &pb.ConnectRequest_TypingStart{TypingStart: &pb.TypingCommand{ChatId: chatID}},
		}); err != nil {
			t.Fatal(err)
		}
		start := recv().GetTypingStart()
		if start.GetUserId() != recipientID || start.GetChatId() != chatID {
			t.Fatalf("unexpected typing.start notification: %v", start)
		}
		if err := recipient.Send(&pb.ConnectRequest{
			RequestId: "typing-stop",
			Event:     &pb.ConnectRequest_TypingStop{TypingStop: &pb.TypingCommand{ChatId: chatID}},
		}); err != nil {
			t.Fatal(err)
		}
		stop := recv().GetTypingStop()
		if stop.GetUserId() != recipientID || stop.GetChatId() != chatID {
			t.Fatalf("unexpected typing.stop notification: %v", stop)
		}
	})
	select {
	case message := <-published:
		t.Fatalf("unexpected extra publication: %+v", message)
	default:
	}

	t.Run("unary chat methods", func(t *testing.T) {
		testChatUnary(t, ctx, client, store, chatID, senderID, ack.GetMessageAck().GetMessageId())
	})
}

func testChatUnary(t *testing.T, ctx context.Context, client pb.ChatServiceClient, store *repo.PostgresRepository, chatID, sender, latestID string) {
	t.Helper()
	const third = "21d51ef1-66ab-4c0a-a855-6ac43a29d50d"
	const eventID = "7e3ddde1-57c4-48b2-a0ac-68ac8bc70b17"
	viewer := metadata.AppendToOutgoingContext(ctx, "x-user-id", sender)
	outsider := metadata.AppendToOutgoingContext(ctx, "x-user-id", third)
	peerStream, err := client.Connect(outsider)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := peerStream.Header(); err != nil {
		t.Fatal(err)
	}
	createdChat, err := client.CreateChat(ctx, &pb.CreateChatRequest{
		FirstUserId:  sender,
		SecondUserId: third,
		EventId:      new(eventID),
	})
	if err != nil || !createdChat.GetCreated() || createdChat.GetChatId() == "" ||
		createdChat.GetChat().GetEventId() != eventID {
		t.Fatalf("create chat = %v, error = %v", createdChat, err)
	}
	notice, err := peerStream.Recv()
	if err != nil || notice.GetChatCreated().GetChatId() != createdChat.GetChatId() || notice.RequestId != nil {
		t.Fatalf("chat created event = %v, error = %v", notice, err)
	}
	direct, err := client.GetChat(outsider, &pb.GetChatRequest{ChatId: createdChat.GetChatId()})
	if err != nil || len(direct.GetChat().GetMemberIds()) != 2 ||
		direct.GetChat().MatchId != nil || direct.GetChat().GetEventId() != eventID {
		t.Fatalf("direct chat = %v, error = %v", direct, err)
	}
	replayed, err := client.CreateChat(ctx, &pb.CreateChatRequest{
		FirstUserId:  strings.ToUpper(third),
		SecondUserId: sender,
	})
	if err != nil || replayed.GetCreated() || replayed.GetChatId() != createdChat.GetChatId() ||
		replayed.GetChat().GetEventId() != eventID {
		t.Fatalf("repeat create chat = %v, error = %v", replayed, err)
	}
	for _, invalidID := range []string{"", "not-a-uuid", strings.ToUpper(sender)} {
		_, err := client.CreateChat(ctx, &pb.CreateChatRequest{FirstUserId: sender, SecondUserId: invalidID})
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("create chat with second ID %q: %v, want InvalidArgument", invalidID, err)
		}
	}
	const matchID = "9a27aac8-5cc1-4f07-9860-604a74605c0e"
	matched, created, err := service.NewDialogs(store, nil, nil).CreateChat(ctx, dto.CreateChatInput{
		UserID:       sender,
		FirstUserID:  sender,
		SecondUserID: third,
		Type:         dto.ChatTypeDirect,
		MatchID:      new(matchID),
	})
	if err != nil || created || matched.ID != createdChat.GetChatId() || matched.MatchID == nil || *matched.MatchID != matchID ||
		matched.EventID == nil || *matched.EventID != eventID {
		t.Fatalf("attach match = %+v, created = %t, error = %v", matched, created, err)
	}
	page, err := client.ListChats(viewer, &pb.ListChatsRequest{Limit: 1})
	if err != nil || len(page.GetItems()) != 1 || page.GetNextCursor() == "" {
		t.Fatalf("chat page = %v, error = %v", page, err)
	}
	next, err := client.ListChats(viewer, &pb.ListChatsRequest{Limit: 1, Cursor: page.GetNextCursor()})
	if err != nil || len(next.GetItems()) != 1 || next.GetNextCursor() == "" ||
		next.GetItems()[0].GetChatId() == page.GetItems()[0].GetChatId() {
		t.Fatalf("next chat page = %v, error = %v", next, err)
	}
	details, err := client.GetChat(viewer, &pb.GetChatRequest{ChatId: chatID})
	if err != nil || details.GetChat().GetLastMessage().GetMessageId() != latestID ||
		details.GetChat().GetUnreadCount() != 1 || details.GetChat().GetPeerLastReadMessageId() != latestID {
		t.Fatalf("chat details = %v, error = %v", details, err)
	}
	if _, err := client.GetChat(outsider, &pb.GetChatRequest{ChatId: chatID}); status.Code(err) != codes.NotFound {
		t.Fatalf("get chat as outsider: %v", err)
	}
	if _, err := client.ListChatMessages(outsider, &pb.ListChatMessagesRequest{ChatId: chatID}); status.Code(err) != codes.NotFound {
		t.Fatalf("get chat history as outsider: %v", err)
	}

	history, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, Limit: 1})
	if err != nil || len(history.GetItems()) != 1 || history.GetItems()[0].GetMessageId() != latestID ||
		history.GetNextCursor() == "" || history.GetSyncCursor() == "" {
		t.Fatalf("latest history = %v, error = %v", history, err)
	}
	newMessage, created, err := store.SaveMessage(ctx, dto.Message{
		ChatID: chatID, SenderID: sender, ClientMessageID: "87ac64c8-1c45-461f-af98-83238dc34ab7", Text: "new since first page",
	})
	if err != nil || !created {
		t.Fatalf("save new message = %v, error = %v", newMessage, err)
	}
	older, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, Before: history.GetNextCursor(), Limit: 1})
	if err != nil || len(older.GetItems()) != 1 || older.GetItems()[0].GetText() != "changed" ||
		older.GetNextCursor() == "" || older.GetSyncCursor() != history.GetSyncCursor() {
		t.Fatalf("older history = %v, error = %v", older, err)
	}
	oldest, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, Before: older.GetNextCursor(), Limit: 1})
	if err != nil || len(oldest.GetItems()) != 1 || oldest.GetItems()[0].GetText() != "hello" ||
		oldest.GetNextCursor() != "" || oldest.GetSyncCursor() != history.GetSyncCursor() {
		t.Fatalf("oldest history = %v, error = %v", oldest, err)
	}
	missed, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, After: oldest.GetSyncCursor()})
	if err != nil || len(missed.GetItems()) != 1 || missed.GetItems()[0].GetMessageId() != newMessage.ID ||
		missed.GetSyncCursor() == oldest.GetSyncCursor() {
		t.Fatalf("history after cursor = %v, error = %v", missed, err)
	}
	upToDate, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, After: missed.GetSyncCursor()})
	if err != nil || len(upToDate.GetItems()) != 0 || upToDate.GetSyncCursor() != missed.GetSyncCursor() {
		t.Fatalf("up-to-date history = %v, error = %v", upToDate, err)
	}
}
