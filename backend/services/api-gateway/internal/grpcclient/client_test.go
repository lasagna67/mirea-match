package grpcclient

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func TestClientSendsRequestID(t *testing.T) {
	unaryMetadata := make(chan metadata.MD, 2)
	streamMetadata := make(chan metadata.MD, 1)
	server := grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			unaryMetadata <- md
			return handler(ctx, req)
		}),
		grpc.StreamInterceptor(func(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
			md, _ := metadata.FromIncomingContext(stream.Context())
			streamMetadata <- md
			return handler(srv, stream)
		}),
	)
	healthpb.RegisterHealthServer(server, health.NewServer())
	listener := bufconn.Listen(64 * 1024)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()

	conn, err := New("passthrough:///gateway-test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := healthpb.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var gatewayCtx context.Context
	response := httptest.NewRecorder()
	requestid.Assign(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gatewayCtx = r.Context()
	})).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	id := response.Header().Get("X-Request-ID")
	gatewayCtx = metadata.AppendToOutgoingContext(gatewayCtx, "x-request-id", "old-id", "example", "preserved")

	if _, err := client.Check(gatewayCtx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	watch, err := client.Watch(gatewayCtx, &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := watch.Recv(); err != nil {
		t.Fatal(err)
	}
	for _, md := range []metadata.MD{<-unaryMetadata, <-streamMetadata} {
		if got := md.Get("x-request-id"); len(got) != 1 || got[0] != id || id == "" {
			t.Fatalf("RPC request IDs = %v, want gateway request ID %q", got, id)
		}
		if got := md.Get("example"); len(got) != 1 || got[0] != "preserved" {
			t.Fatalf("other outgoing metadata was lost: %v", got)
		}
	}

	if _, err := client.Check(ctx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	if got := (<-unaryMetadata).Get("x-request-id"); len(got) != 1 || got[0] == "" || got[0] == id {
		t.Fatalf("background RPC should get its own request ID, got %v", got)
	}
}
