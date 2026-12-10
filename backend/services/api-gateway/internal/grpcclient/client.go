package grpcclient

import (
	"context"
	"crypto/rand"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const requestIDKey = "x-request-id"

// New creates a Gateway client connection that puts a request ID on every RPC.
func New(target string, options ...grpc.DialOption) (*grpc.ClientConn, error) {
	options = append(options, grpc.WithChainUnaryInterceptor(unaryRequestID), grpc.WithChainStreamInterceptor(streamRequestID))
	return grpc.NewClient(target, options...)
}

func unaryRequestID(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	return invoke(withRequestID(ctx), method, req, reply, cc, opts...)
}

func streamRequestID(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, stream grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	return stream(withRequestID(ctx), desc, cc, method, opts...)
}

func withRequestID(ctx context.Context) context.Context {
	id := requestid.FromContext(ctx)
	if id == "" {
		id = rand.Text()
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	if md == nil {
		md = metadata.MD{}
	}
	md.Set(requestIDKey, id)
	return metadata.NewOutgoingContext(ctx, md)
}
