package repo_test

import (
	"context"
	"crypto/rand"
	"errors"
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
	eventChat, created, err := service.NewDialogs(store).CreateChat(ctx, dto.CreateChatInput{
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

	t.Run("stream sends ack and delivers saved reply", func(t *testing.T) {
		testChatStream(t, store, chat.ID, sender, otherUser, saved.ID)
	})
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
	pb.RegisterChatServiceServer(server, handler.NewChat(hub.New(), messages, service.NewDialogs(store)))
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
	createdChat, err := client.CreateChat(ctx, &pb.CreateChatRequest{
		FirstUserId:  sender,
		SecondUserId: third,
		EventId:      new(eventID),
	})
	if err != nil || !createdChat.GetCreated() || createdChat.GetChatId() == "" ||
		createdChat.GetChat().GetEventId() != eventID {
		t.Fatalf("create chat = %v, error = %v", createdChat, err)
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
	matched, created, err := service.NewDialogs(store).CreateChat(ctx, dto.CreateChatInput{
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
	if err != nil || details.GetChat().GetLastMessage().GetMessageId() != latestID {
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
	older, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, Before: history.GetNextCursor()})
	if err != nil || len(older.GetItems()) != 2 || older.GetItems()[0].GetText() != "hello" ||
		older.GetItems()[1].GetText() != "changed" {
		t.Fatalf("older history = %v, error = %v", older, err)
	}
	missed, err := client.ListChatMessages(viewer, &pb.ListChatMessagesRequest{ChatId: chatID, After: older.GetSyncCursor()})
	if err != nil || len(missed.GetItems()) != 1 || missed.GetItems()[0].GetMessageId() != latestID {
		t.Fatalf("history after cursor = %v, error = %v", missed, err)
	}
}
