package handler

import (
	"context"
	"errors"
	"io"
	"strings"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/handler/readpump"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/handler/writepump"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const sendBufferSize = 64

type Chat struct {
	pb.UnimplementedChatServiceServer
	hub      *hub.Hub
	messages *service.Messages
	dialogs  *service.Dialogs
}

func NewChat(h *hub.Hub, messages *service.Messages, dialogs *service.Dialogs) *Chat {
	return &Chat{hub: h, messages: messages, dialogs: dialogs}
}

func userIDFromContext(ctx context.Context) (string, error) {
	ids := metadata.ValueFromIncomingContext(ctx, "x-user-id")
	if len(ids) != 1 || !service.ValidUserID(ids[0]) {
		return "", status.Error(codes.Unauthenticated, "authenticated user ID is required")
	}
	return strings.ToLower(ids[0]), nil
}

func (h *Chat) Connect(stream pb.ChatService_ConnectServer) error {
	userID, err := userIDFromContext(stream.Context())
	if err != nil {
		return err
	}
	if h.messages == nil {
		return status.Error(codes.Unavailable, "chat storage unavailable")
	}
	client := hub.NewClient(userID, sendBufferSize)
	h.hub.Register(client)
	defer h.hub.Unregister(client)
	// Gateway waits for these headers before accepting the WebSocket Upgrade.
	if err := stream.SendHeader(nil); err != nil {
		return err
	}

	readDone, writeDone := make(chan error, 1), make(chan error, 1)
	go func() { readDone <- readpump.Run(stream, h.hub, client, userID, h.messages) }()
	go func() { writeDone <- writepump.Run(stream, client.Send) }()

	select {
	case <-client.Done:
		return status.Error(codes.ResourceExhausted, "chat send queue is full")
	case err := <-readDone:
		if !errors.Is(err, io.EOF) {
			return err
		}
		// A client half-close still allows queued acknowledgements to be sent.
		h.hub.Unregister(client)
		return <-writeDone
	case err := <-writeDone:
		if err == nil {
			return status.Error(codes.ResourceExhausted, "chat send queue is full")
		}
		return err
	case <-stream.Context().Done():
		return status.FromContextError(stream.Context().Err()).Err()
	}
}
