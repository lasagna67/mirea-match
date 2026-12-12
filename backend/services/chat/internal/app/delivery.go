package app

import (
	"context"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/handler"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/hub"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/repo"
	"github.com/lasagna67/mirea-match/backend/services/chat/internal/service"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/grpcserver"
)

type Delivery struct {
	server *grpcserver.Server
}

func NewDelivery(infra *Infra) *Delivery {
	infra.server.RegisterHealth()
	var messages *service.Messages
	var dialogs *service.Dialogs
	if db := infra.Postgres(); db != nil {
		repository := repo.NewRepository(db.Pool())
		messages = service.NewMessages(repository)
		dialogs = service.NewDialogs(repository)
	}
	pb.RegisterChatServiceServer(infra.server, handler.NewChat(hub.New(), messages, dialogs))
	return &Delivery{server: infra.server}
}

func (d *Delivery) Run(ctx context.Context) error {
	return d.server.Run(ctx)
}
