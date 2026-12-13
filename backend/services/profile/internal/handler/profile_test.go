package handler

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const userID = "00000000-0000-0000-0000-000000000001"

func TestUpdateOwnProfileRPC(t *testing.T) {
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	received := make(chan dto.Changes, 1)
	profilev1.RegisterProfileServiceServer(server, NewHandler(profileServiceStub{updates: received}))
	go server.Serve(listener)
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///profile",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := profilev1.NewProfileServiceClient(conn)
	resp, err := client.UpdateOwnProfile(ctx, &profilev1.UpdateOwnProfileRequest{
		UserId:  userID,
		Changes: &profilev1.ProfileChanges{TagIds: &profilev1.IdList{}},
	})
	if err != nil || resp.GetProfile().GetUserId() != userID {
		t.Fatalf("UpdateOwnProfile() = %v, %v", resp, err)
	}
	select {
	case changes := <-received:
		if changes.TagIDs == nil || len(*changes.TagIDs) != 0 || changes.GoalIDs != nil {
			t.Fatalf("service received unexpected changes: %+v", changes)
		}
	default:
		t.Fatal("service did not receive the update")
	}
}

func TestProfileRPCValidation(t *testing.T) {
	h := NewHandler(profileServiceStub{})
	ctx := context.Background()

	_, err := h.GetOwnProfile(ctx, &profilev1.GetOwnProfileRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("missing caller = %v, want Unauthenticated", err)
	}
}

func TestProfileRPCError(t *testing.T) {
	for _, tt := range []struct {
		err  error
		code codes.Code
	}{
		{profileerrors.ErrProfileNotFound, codes.NotFound},
		{profileerrors.ErrDatabaseUnavailable, codes.Unavailable},
		{profileerrors.ErrMatchCheckUnavailable, codes.Unavailable},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private database detail"), codes.Internal},
	} {
		h := NewHandler(profileServiceStub{readErr: tt.err})
		_, err := h.GetOwnProfile(context.Background(), &profilev1.GetOwnProfileRequest{UserId: userID})
		if status.Code(err) != tt.code {
			t.Errorf("GetOwnProfile() with %v = %v, want code %v", tt.err, err, tt.code)
		}
		if tt.code == codes.Internal && status.Convert(err).Message() == tt.err.Error() {
			t.Error("internal error details reached the client")
		}
	}
}

func TestProfileCatalogReferenceErrors(t *testing.T) {
	for _, tt := range []struct {
		err   error
		field string
	}{
		{profileerrors.ErrUnknownProfileTag, "tagIds"},
		{profileerrors.ErrUnknownProfileGoal, "goalIds"},
	} {
		got := status.Convert(rpcError(tt.err))
		details := got.Details()
		if got.Code() != codes.InvalidArgument || len(details) != 1 {
			t.Fatalf("unexpected status for %s: %v", tt.field, got)
		}
		violation, ok := details[0].(*errdetails.BadRequest)
		if !ok || len(violation.GetFieldViolations()) != 1 || violation.GetFieldViolations()[0].GetField() != tt.field {
			t.Fatalf("unexpected error details for %s: %v", tt.field, details)
		}
	}
}

type profileServiceStub struct {
	service.Service
	updates chan dto.Changes
	readErr error
}

func (s profileServiceStub) GetOwnProfile(context.Context, string) (dto.OwnProfile, error) {
	return dto.OwnProfile{}, s.readErr
}

func (s profileServiceStub) UpdateOwnProfile(_ context.Context, id string, changes dto.Changes) (dto.OwnProfile, error) {
	s.updates <- changes
	return dto.OwnProfile{UserID: id}, nil
}
