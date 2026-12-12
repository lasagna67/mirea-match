package app

import (
	"context"
	"testing"

	"github.com/lasagna67/mirea-match/backend/services/chat/internal/config"
	"github.com/lasagna67/mirea-match/backend/services/chat/pkg/grpcserver"
)

type matchConsumerFunc func(context.Context) error

func (f matchConsumerFunc) Run(ctx context.Context) error {
	return f(ctx)
}

func TestRunStopsMatchConsumerOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	stopped := make(chan struct{})
	app := &App{
		delivery: &Delivery{server: grpcserver.NewServer(config.GRPCConfig{}, nil)},
		consumer: matchConsumerFunc(func(ctx context.Context) error {
			<-ctx.Done()
			close(stopped)
			return ctx.Err()
		}),
	}
	if err := app.Run(ctx); err != nil {
		t.Fatalf("expected a clean shutdown, got %v", err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("Run returned before the consumer stopped")
	}
}
