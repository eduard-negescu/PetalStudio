package ws

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client is a single authenticated WebSocket connection.
type Client struct {
	hub     *Hub
	conn    *websocket.Conn
	send    chan []byte
	userID  uint
	isAdmin bool

	mu     sync.RWMutex
	topics map[string]struct{}
}

// ServeConn registers a freshly upgraded connection and starts its pumps.
// The connection is closed when either pump exits.
func (h *Hub) ServeConn(conn *websocket.Conn, userID uint, isAdmin bool) {
	c := &Client{
		hub:     h,
		conn:    conn,
		send:    make(chan []byte, 32),
		userID:  userID,
		isAdmin: isAdmin,
		topics:  make(map[string]struct{}),
	}

	h.add(c)

	c.subscribe(fmt.Sprintf("user:%d", userID))
	if isAdmin {
		c.subscribe("admin")
		c.subscribe("admin:notifications")
	}

	go c.writePump()
	go c.readPump()
}

func (c *Client) subscribed(topic string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.topics[topic]
	return ok
}

func (c *Client) subscribe(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.topics[topic] = struct{}{}
}

func (c *Client) unsubscribe(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.topics, topic)
}

func (c *Client) enqueue(msg Message) {
	b, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.send <- b:
	default:
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.remove(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var in Message
		if err := json.Unmarshal(raw, &in); err != nil {
			c.enqueue(Message{Type: "error", Data: "mesaj invalid"})
			continue
		}

		switch in.Type {
		case "subscribe":
			if in.Topic == "" {
				c.enqueue(Message{Type: "error", Data: "topic lipsă"})
				continue
			}
			if !c.hub.CanSubscribe(c, in.Topic) {
				c.enqueue(Message{Type: "error", Topic: in.Topic, Data: "acces interzis"})
				continue
			}
			c.subscribe(in.Topic)
			c.enqueue(Message{Type: "subscribed", Topic: in.Topic})
		case "unsubscribe":
			c.unsubscribe(in.Topic)
			c.enqueue(Message{Type: "unsubscribed", Topic: in.Topic})
		case "ping":
			c.enqueue(Message{Type: "pong"})
		default:
			c.enqueue(Message{Type: "error", Data: "acțiune necunoscută"})
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
