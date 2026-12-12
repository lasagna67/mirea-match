package hub

import (
	"sync"
	"testing"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
)

func TestHubRoutesToActiveSessions(t *testing.T) {
	h := New()
	first, second := NewClient("user", 1), NewClient("user", 1)
	other := NewClient("other", 1)
	h.Register(first)
	h.Register(first)
	h.Register(second)
	h.Register(other)

	msg := &pb.ConnectResponse{}
	h.Deliver("user", msg)
	if got := <-second.Send; got != msg {
		t.Fatal("second session received the wrong message")
	}
	h.Deliver("user", msg)
	if got := <-first.Send; got != msg {
		t.Fatal("first session lost its queued message")
	}
	select {
	case _, open := <-first.Send:
		if open {
			t.Fatal("first session received a message after disconnect")
		}
	default:
		t.Fatal("full queue was not closed")
	}
	h.Unregister(first)
	h.Unregister(first)
	h.Register(first)
	if got := <-second.Send; got != msg {
		t.Fatal("second session received the wrong message")
	}
	h.Deliver("user", msg)
	if got := <-second.Send; got != msg {
		t.Fatal("active session did not receive subsequent delivery")
	}
	select {
	case <-other.Send:
		t.Fatal("message leaked to another user")
	default:
	}
}

func TestHubDeliverDuringUnregister(t *testing.T) {
	h := New()
	client := NewClient("user", 1)
	h.Register(client)

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			h.Deliver("user", &pb.ConnectResponse{})
		}
	})
	h.Unregister(client)
	wg.Wait()
	for range client.Send {
	}
}
