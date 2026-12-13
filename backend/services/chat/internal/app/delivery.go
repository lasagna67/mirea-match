package app

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra, sessions *hub.Hub, messages *service.Messages, dialogs *service.Dialogs) *Delivery {
	infra.server.RegisterHealth()
	pb.RegisterChatServiceServer(infra.server, handler.NewChat(sessions, messages, dialogs))
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
