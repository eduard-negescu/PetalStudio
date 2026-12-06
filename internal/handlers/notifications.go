package handlers

import (
	"context"
	"fmt"

	"petalstudio/internal/models"
	"petalstudio/internal/ws"
)

// wsOrderEvent builds the WebSocket payload for an order lifecycle event.
func wsOrderEvent(typ string, o *models.Order) ws.Message {
	return ws.Message{
		Type: typ,
		Data: map[string]any{
			"order_id":       o.ID,
			"order_number":   o.OrderNumber,
			"status":         string(o.Status),
			"status_label":   models.OrderStatusLabel(o.Status),
			"payment_status": string(o.PaymentStatus),
			"total":          models.FormatRON(o.TotalBani),
			"recipient":      o.RecipientName,
		},
	}
}

// notifyUser persists a notification for the customer and pushes it over the
// user's personal topic and the order tracking topic.
func (s *Server) notifyUser(ctx context.Context, userID uint, typ, msg string, o *models.Order) {
	n := models.Notification{UserID: &userID, Type: typ, Message: msg}
	if err := s.db.WithContext(ctx).Create(&n).Error; err != nil {
		return
	}
	payload := ws.Message{
		Type: "notification",
		Data: map[string]any{
			"id":      n.ID,
			"type":    typ,
			"message": msg,
		},
	}
	s.hub.Publish(fmt.Sprintf("user:%d", userID), payload)
	if o != nil {
		s.hub.Publish(fmt.Sprintf("order:%d", o.ID), wsOrderEvent(typ, o))
	}
}
