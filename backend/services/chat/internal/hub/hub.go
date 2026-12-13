package hub

import (
	"slices"
	"sync"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/chat/v1"
)

// Client represents one gRPC stream. Create a new client for every connection.
type Client struct {
	Send <-chan *pb.ConnectResponse
	Done <-chan struct{}

	userID string
	send   chan *pb.ConnectResponse
	done   chan struct{}
	closed bool
}

func NewClient(userID string, bufferSize int) *Client {
	send := make(chan *pb.ConnectResponse, bufferSize)
	done := make(chan struct{})
	return &Client{Send: send, Done: done, userID: userID, send: send, done: done}
}

type Hub struct {
	mu      sync.Mutex
	clients map[string]map[*Client]struct{}
}

func New() *Hub {
	return &Hub{clients: make(map[string]map[*Client]struct{})}
}

// Register adds a client to its hub. A disconnected client cannot be reused.
func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.closed {
		return
	}
	sessions := h.clients[client.userID]
	if sessions == nil {
		sessions = make(map[*Client]struct{})
		h.clients[client.userID] = sessions
	}
	sessions[client] = struct{}{}
}

// Unregister removes the stream and closes its Send queue.
func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.unregisterLocked(client)
}

func (h *Hub) unregisterLocked(client *Client) {
	sessions := h.clients[client.userID]
	if _, ok := sessions[client]; !ok {
		return
	}
	delete(sessions, client)
	if len(sessions) == 0 {
		delete(h.clients, client.userID)
	}
	client.closed = true
	close(client.send)
	close(client.done)
}

// Deliver queues an event for the user's active streams, skipping excluded sessions.
func (h *Hub) Deliver(userID string, msg *pb.ConnectResponse, excluded ...*Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients[userID] {
		if !slices.Contains(excluded, client) {
			h.enqueueLocked(client, msg)
		}
	}
}

// DeliverTo queues a reply for the session that sent the command.
func (h *Hub) DeliverTo(client *Client, msg *pb.ConnectResponse) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.userID][client]; ok {
		h.enqueueLocked(client, msg)
	}
}

func (h *Hub) ChatCreated(chatID string, members []string) {
	msg := &pb.ConnectResponse{Event: &pb.ConnectResponse_ChatCreated{ChatCreated: &pb.ChatLifecycleNotification{ChatId: chatID}}}
	for _, member := range members {
		h.Deliver(member, msg)
	}
}

func (h *Hub) enqueueLocked(client *Client, msg *pb.ConnectResponse) {
	select {
	case client.send <- msg:
	default:
		h.unregisterLocked(client)
	}
}
