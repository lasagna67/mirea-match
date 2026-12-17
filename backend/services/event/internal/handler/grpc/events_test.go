package grpc_test

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"testing"
	"time"

	eventv1 "github.com/lasagna67/mirea-match/backend/api/gen/event/v1"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/domain"
	eventgrpc "github.com/lasagna67/mirea-match/backend/services/event/internal/handler/grpc"
	"github.com/lasagna67/mirea-match/backend/services/event/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const (
	eventID = "692eb923-518b-4b6a-9c44-71ac6727497e"
	actorID = "d48b72dd-f191-4d2a-abb8-13213955e996"
)

func TestEventServiceOverGRPC(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	t.Cleanup(func() { _ = listener.Close() })
	server := grpc.NewServer()
	const organizerName = "Анна Петрова"
	events := service.New(eventRepo{}, organizerStub{name: organizerName})
	eventv1.RegisterEventServiceServer(server, eventgrpc.New(events, slog.Default()))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///event-test",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := eventv1.NewEventServiceClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	request := &eventv1.CreateEventRequest{
		AuthorId: actorID, AuthorName: "Имя от вызывающего", AuthorRoles: []string{"ADMIN"},
		Title: "Встреча", Description: "Описание", Date: "2027-01-20",
	}
	response, err := client.CreateEvent(ctx, request)
	card := response.GetEvent().GetCard()
	if err != nil || card.GetEventId() != eventID || card.GetOrganizer().GetDisplayName() != organizerName ||
		response.GetEvent().GetDescription() != request.GetDescription() {
		t.Fatalf("unexpected create response: %v, %v", response, err)
	}

	request.AuthorRoles = []string{"TEACHER"}
	if _, err := client.CreateEvent(ctx, request); err != nil {
		t.Fatalf("teacher creating an event: %v", err)
	}
	request.Tags = &eventv1.EventTagIDs{Ids: []string{"invalid"}}
	if _, err := client.CreateEvent(ctx, request); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unsupported create tags: %v", err)
	}
	request.Tags = nil
	request.Date = "2027-02-29"
	_, err = client.CreateEvent(ctx, request)
	invalid := status.Convert(err)
	details := invalid.Details()
	if invalid.Code() != codes.InvalidArgument || len(details) != 1 {
		t.Fatalf("expected structured validation error, got %v", err)
	}
	fields, ok := details[0].(*errdetails.BadRequest)
	if !ok || len(fields.GetFieldViolations()) != 1 || fields.GetFieldViolations()[0].GetField() != "date" {
		t.Fatalf("unexpected validation details: %v", details)
	}

	patch := &eventv1.UpdateEventRequest{AuthorId: actorID, EventId: eventID, AuthorRoles: []string{"TEACHER"}}
	if _, err := client.UpdateEvent(ctx, patch); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty patch: %v", err)
	}
	patch.Tags = &eventv1.EventTagIDs{}
	if _, err := client.UpdateEvent(ctx, patch); err != nil {
		t.Fatalf("explicit empty tags: %v", err)
	}
	patch.Tags.Ids = []string{"invalid"}
	if _, err := client.UpdateEvent(ctx, patch); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unsupported update tags: %v", err)
	}

	request.AuthorRoles = []string{"STUDENT"}
	if _, err := client.CreateEvent(ctx, request); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("student creating an event: %v", err)
	}
	if _, err := client.GetEvent(ctx, &eventv1.GetEventRequest{UserId: actorID, EventId: eventID}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing event: %v", err)
	}

	for _, tt := range []struct {
		authorID, role, targetID string
		want                     codes.Code
	}{
		{actorID, "TEACHER", studentID, codes.OK},
		{actorID, "TEACHER", "invalid", codes.InvalidArgument},
		{actorID, "STUDENT", studentID, codes.PermissionDenied},
		{actorID, "ADMIN", studentID, codes.PermissionDenied},
		{"", "TEACHER", studentID, codes.Unauthenticated},
		{studentID, "TEACHER", actorID, codes.PermissionDenied},
	} {
		_, err := client.RejectEventMember(ctx, &eventv1.RejectEventMemberRequest{
			AuthorId: tt.authorID, EventId: eventID, StudentId: tt.targetID, AuthorRoles: []string{tt.role},
		})
		if status.Code(err) != tt.want {
			t.Errorf("reject event member %+v: %v", tt, err)
		}
	}
}

type organizerStub struct {
	service.ProfileProvider
	name string
}

func (p organizerStub) OrganizerName(_ context.Context, userID string) (string, error) {
	if userID != actorID {
		return "", errors.New("unexpected organizer ID")
	}
	return p.name, nil
}

type eventRepo struct{ service.Repository }

const studentID = "78823658-a9dd-4f75-b38a-a4309ec0116a"

func (eventRepo) RejectEventMember(_ context.Context, author, event, student string) error {
	if author != actorID {
		return domain.ErrForbidden
	}
	if event != eventID || student != studentID {
		return errors.New("unexpected event or student ID")
	}
	return nil
}

func (eventRepo) CreateEvent(_ context.Context, params service.CreateParams) (domain.EventDetail, error) {
	if params.AuthorID != actorID {
		return domain.EventDetail{}, errors.New("unexpected author ID")
	}
	return domain.EventDetail{
		EventCard:   domain.EventCard{ID: eventID, Title: params.Title, Date: params.Date, AuthorID: params.AuthorID, AuthorName: params.AuthorName},
		Description: params.Description,
	}, nil
}

func (eventRepo) UpdateEvent(_ context.Context, _, _ string, changes domain.EventChanges) (domain.EventDetail, error) {
	if changes.TagIDs == nil || len(changes.TagIDs) != 0 {
		return domain.EventDetail{}, errors.New("expected an explicit empty tag list")
	}
	return domain.EventDetail{}, nil
}

func (eventRepo) GetEvent(context.Context, string, string) (domain.EventDetail, error) {
	return domain.EventDetail{}, domain.ErrEventNotFound
}
