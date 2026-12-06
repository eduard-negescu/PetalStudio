package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/websocket"

	"petalstudio/internal/middleware"
	"petalstudio/internal/models"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     sameOrigin,
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func (s *Server) websocket(w http.ResponseWriter, r *http.Request) {
	u := middleware.User(r.Context())
	if u == nil {
		http.Error(w, "autentificare necesară", http.StatusUnauthorized)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	s.hub.ServeConn(conn, u.ID, u.IsAdmin())
}

// authorizeTopic gates topic subscriptions: admins may read everything, users
// only their own notification topic and their own orders.
func (s *Server) authorizeTopic(userID uint, isAdmin bool, topic string) bool {
	switch {
	case topic == "admin" || topic == "admin:notifications":
		return isAdmin
	case strings.HasPrefix(topic, "user:"):
		id := parseUint(strings.TrimPrefix(topic, "user:"))
		return id != 0 && (isAdmin || id == userID)
	case strings.HasPrefix(topic, "order:"):
		id := parseUint(strings.TrimPrefix(topic, "order:"))
		if id == 0 {
			return false
		}
		var o models.Order
		if err := s.db.Select("id, user_id").First(&o, id).Error; err != nil {
			return false
		}
		return isAdmin || o.UserID == userID
	}
	return false
}
