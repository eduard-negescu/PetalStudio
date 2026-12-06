package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/middleware"
	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

func (s *Server) checkoutPage(w http.ResponseWriter, r *http.Request) {
	u := middleware.User(r.Context())
	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea coșului")
		return
	}
	if cart.IsEmpty() {
		auth.Flash(r.Context(), s.sm, "Coșul este gol. Alege mai întâi un buchet.")
		http.Redirect(w, r, "/cos", http.StatusSeeOther)
		return
	}

	tomorrow := time.Now().AddDate(0, 0, 1)
	d := s.pageData(r)
	d.Title = "Checkout · PetalStudio"
	s.render(w, r, http.StatusOK, views.CheckoutPage(d, views.CheckoutData{
		Cart:    cart,
		MinDate: tomorrow.Format("2006-01-02"),
		Form: views.CheckoutForm{
			RecipientName: u.FullName,
			DeliveryCity:  "București",
			DeliveryDate:  tomorrow.Format("2006-01-02"),
		},
	}))
}

func (s *Server) checkoutPost(w http.ResponseWriter, r *http.Request) {
	u := middleware.User(r.Context())

	form := views.CheckoutForm{
		RecipientName:   strings.TrimSpace(r.FormValue("recipient_name")),
		RecipientPhone:  strings.TrimSpace(r.FormValue("recipient_phone")),
		DeliveryAddress: strings.TrimSpace(r.FormValue("delivery_address")),
		DeliveryCity:    strings.TrimSpace(r.FormValue("delivery_city")),
		DeliveryDate:    strings.TrimSpace(r.FormValue("delivery_date")),
		CardMessage:     strings.TrimSpace(r.FormValue("card_message")),
		Notes:           strings.TrimSpace(r.FormValue("notes")),
	}

	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea coșului")
		return
	}

	fail := func(msg string) {
		d := s.pageData(r)
		d.Title = "Checkout · PetalStudio"
		s.render(w, r, http.StatusBadRequest, views.CheckoutPage(d, views.CheckoutData{
			Cart:    cart,
			Form:    form,
			Error:   msg,
			MinDate: time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
		}))
	}

	if cart.IsEmpty() {
		auth.Flash(r.Context(), s.sm, "Coșul este gol.")
		http.Redirect(w, r, "/cos", http.StatusSeeOther)
		return
	}
	if form.RecipientName == "" || form.RecipientPhone == "" || form.DeliveryAddress == "" || form.DeliveryCity == "" {
		fail("Completează numele, telefonul, adresa și orașul destinatarului.")
		return
	}
	deliveryDate, err := time.ParseInLocation("2006-01-02", form.DeliveryDate, time.Local)
	if err != nil {
		fail("Alege o dată de livrare validă.")
		return
	}
	tomorrow := time.Now().Local().AddDate(0, 0, 1)
	tomorrow = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.Local)
	if deliveryDate.Before(tomorrow) {
		fail("Data livrării trebuie să fie cel puțin mâine.")
		return
	}

	order, err := s.placeOrder(r, u, cart, form, deliveryDate)
	if err != nil {
		slog.Error("place order", "err", err)
		fail("Comanda nu a putut fi înregistrată: " + err.Error())
		return
	}

	s.hub.Publish("admin", wsOrderEvent("order_new", order))
	s.hub.Publish("admin:notifications", wsOrderEvent("order_new", order))

	if !s.pay.Enabled() {
		auth.Flash(r.Context(), s.sm, "Comanda a fost înregistrată. Plata online nu este configurată în acest mediu.")
		http.Redirect(w, r, "/comanda/"+order.OrderNumber+"/succes", http.StatusSeeOther)
		return
	}

	order.User = *u
	successURL := s.cfg.BaseURL + "/comanda/" + order.OrderNumber + "/succes?session_id={CHECKOUT_SESSION_ID}"
	cancelURL := s.cfg.BaseURL + "/checkout"
	url, err := s.pay.CreateCheckout(order, successURL, cancelURL)
	if err != nil {
		slog.Error("stripe checkout", "err", err, "order", order.OrderNumber)
		auth.Flash(r.Context(), s.sm, "Plata online nu este disponibilă momentan; comanda a fost înregistrată.")
		http.Redirect(w, r, "/comanda/"+order.OrderNumber+"/succes", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// placeOrder recalculates prices server-side, reserves stock and persists the
// order and its item snapshots in a single transaction.
func (s *Server) placeOrder(r *http.Request, u *models.User, cart *models.Cart, form views.CheckoutForm, deliveryDate time.Time) (*models.Order, error) {
	order := &models.Order{
		UserID:          u.ID,
		Status:          models.OrderStatusPending,
		PaymentStatus:   models.PaymentUnpaid,
		RecipientName:   form.RecipientName,
		RecipientPhone:  form.RecipientPhone,
		DeliveryAddress: form.DeliveryAddress,
		DeliveryCity:    form.DeliveryCity,
		DeliveryDate:    deliveryDate,
		CardMessage:     form.CardMessage,
		Notes:           form.Notes,
	}

	token, _ := auth.RandomToken(6)
	order.OrderNumber = "TMP-" + strings.ToUpper(token)

	var items []models.OrderItem
	var total int64

	err := s.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		// Re-read each product so the client cannot tamper with prices or stock.
		for i := range cart.Items {
			ci := cart.Items[i]
			var p models.Product
			if err := tx.First(&p, ci.ProductID).Error; err != nil {
				return fmt.Errorf("produsul %q nu mai există", ci.Product.Name)
			}
			if !p.IsActive {
				return fmt.Errorf("produsul %q nu mai este disponibil", p.Name)
			}
			if ci.Quantity > p.Stock {
				return fmt.Errorf("stoc insuficient pentru %q (disponibil %d)", p.Name, p.Stock)
			}
			items = append(items, models.OrderItem{
				ProductID:           p.ID,
				Quantity:            ci.Quantity,
				UnitPriceBani:       p.PriceBani,
				ProductNameSnapshot: p.Name,
				ProductSlugSnapshot: p.Slug,
				LabelSnapshot:       ci.Label,
			})
			total += p.PriceBani * int64(ci.Quantity)
		}
		if len(items) == 0 {
			return errors.New("coșul este gol")
		}
		order.TotalBani = total

		if err := tx.Create(order).Error; err != nil {
			return err
		}
		order.OrderNumber = fmt.Sprintf("PS-%05d", order.ID)
		if err := tx.Model(order).Update("order_number", order.OrderNumber).Error; err != nil {
			return err
		}

		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		// Reserve stock atomically.
		for _, it := range items {
			res := tx.Model(&models.Product{}).
				Where("id = ? AND stock >= ?", it.ProductID, it.Quantity).
				UpdateColumn("stock", gorm.Expr("stock - ?", it.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("stoc insuficient pentru %q", it.ProductNameSnapshot)
			}
		}

		if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	order.Items = items

	n := models.Notification{
		Type:    "order_new",
		Message: fmt.Sprintf("Comandă nouă %s · %s · %s", order.OrderNumber, order.RecipientName, models.FormatRON(order.TotalBani)),
	}
	s.db.WithContext(r.Context()).Create(&n)

	return order, nil
}
