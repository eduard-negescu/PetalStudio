package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"
)

// Message is the JSON envelope exchanged over the socket.
type Message struct {
	Type  string `json:"type"`
	Topic string `json:"topic,omitempty"`
	Data  any    `json:"data,omitempty"`
}

// Authorizer decides whether a connection may subscribe to a topic.
type Authorizer func(userID uint, isAdmin bool, topic string) bool

// Hub tracks connected clients and fans out messages by topic.
type Hub struct {
	mu        sync.RWMutex
	clients   map[*Client]struct{}
	closed    bool
	authorize Authorizer
}

// NewHub builds a hub using the supplied authorizer.
func NewHub(authorize Authorizer) *Hub {
	return &Hub{
		clients:   make(map[*Client]struct{}),
		authorize: authorize,
	}
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.clients[c] = struct{}{}
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
}

// Publish sends msg to every client subscribed to topic.
func (h *Hub) Publish(topic string, msg Message) {
	msg.Topic = topic
	payload, err := json.Marshal(msg)
	if err != nil {
		slog.Error("ws marshal", "err", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if !c.subscribed(topic) {
			continue
		}
		select {
		case c.send <- payload:
		default:
			// Slow consumer: drop this connection rather than block the hub.
			go h.remove(c)
		}
	}
}

// CanSubscribe asks the authorizer whether the client may join topic.
func (h *Hub) CanSubscribe(c *Client, topic string) bool {
	if h.authorize == nil {
		return false
	}
	return h.authorize(c.userID, c.isAdmin, topic)
}

// ClientCount returns the number of connected clients (useful for tests).
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Close disconnects all clients and marks the hub closed.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for c := range h.clients {
		delete(h.clients, c)
		close(c.send)
		c.conn.Close()
	}
}

// client write timings.
const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)
