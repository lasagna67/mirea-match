package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Server struct {
	addr   string
	log    *logger.Logger
	grpc   *grpc.Server
	health *health.Server
}

func NewServer(addr string, log *logger.Logger) *Server {
	status := health.NewServer()
	status.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	return &Server{addr: addr, log: log, grpc: grpc.NewServer(), health: status}
}

func (s *Server) RegisterHealth() {
	healthpb.RegisterHealthServer(s.grpc, s.health)
}

func (s *Server) RegisterService(desc *grpc.ServiceDesc, implementation any) {
	s.grpc.RegisterService(desc, implementation)
}

// Run owns the listener and drains active RPCs when the context is cancelled.
func (s *Server) Run(ctx context.Context) error {
	if ctx.Err() != nil {
		return nil
	}
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen for gRPC: %w", err)
	}
	s.log.Info("starting gRPC server", "addr", listener.Addr().String())
	return s.serve(ctx, listener)
}

func (s *Server) serve(ctx context.Context, listener net.Listener) error {
	s.health.Resume()
	defer s.health.Shutdown()

	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-ctx.Done():
			s.health.Shutdown()
			timer := time.AfterFunc(10*time.Second, s.grpc.Stop)
			defer timer.Stop()
			s.grpc.GracefulStop()
		case <-done:
		}
	}()

	err := s.grpc.Serve(listener)
	close(done)
	<-stopped
	if errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil {
		return nil
	}
	return err
}

func (s *Server) Close() {
	s.health.Shutdown()
	s.grpc.Stop()
}
