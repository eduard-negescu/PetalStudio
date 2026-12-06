package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/stripe/stripe-go/v82"

	"petalstudio/internal/models"
)

func (s *Server) stripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	event, err := s.pay.ParseWebhook(payload, r.Header.Get("Stripe-Signature"))
	if err != nil {
		slog.Warn("stripe webhook rejected", "err", err)
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "checkout.session.completed", "checkout.session.async_payment_succeeded":
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
			slog.Warn("stripe session decode", "err", err)
			w.WriteHeader(http.StatusOK)
			return
		}
		s.markOrderPaid(r, &sess)
	default:
		slog.Info("stripe event ignored", "type", event.Type)
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) markOrderPaid(r *http.Request, sess *stripe.CheckoutSession) {
	var o models.Order
	q := s.db.WithContext(r.Context())
	if idStr := sess.Metadata["order_id"]; idStr != "" {
		id, _ := strconv.ParseUint(idStr, 10, 64)
		q = q.Where("id = ?", id)
	} else if sess.ClientReferenceID != "" {
		q = q.Where("order_number = ?", sess.ClientReferenceID)
	} else {
		return
	}

	if err := q.Preload("Items").First(&o).Error; err != nil {
		slog.Warn("stripe order not found", "session", sess.ID)
		return
	}
	if o.PaymentStatus == models.PaymentPaid {
		return
	}

	updates := map[string]any{
		"payment_status":    models.PaymentPaid,
		"stripe_session_id": sess.ID,
	}
	if o.Status == models.OrderStatusPending {
		updates["status"] = models.OrderStatusConfirmed
		o.Status = models.OrderStatusConfirmed
	}
	if err := s.db.WithContext(r.Context()).Model(&o).Updates(updates).Error; err != nil {
		slog.Error("update paid order", "err", err, "order", o.OrderNumber)
		return
	}
	o.PaymentStatus = models.PaymentPaid

	msg := "Plata a fost confirmată pentru comanda " + o.OrderNumber + "."
	s.notifyUser(r.Context(), o.UserID, "order_paid", msg, &o)
	s.hub.Publish("admin", wsOrderEvent("order_paid", &o))
}
