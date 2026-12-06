package handlers

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

func (s *Server) cartPage(w http.ResponseWriter, r *http.Request) {
	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea coșului")
		return
	}
	d := s.pageData(r)
	d.Title = "Coș · PetalStudio"
	s.render(w, r, http.StatusOK, views.CartPage(d, views.CartPageData{Cart: cart}))
}

func (s *Server) cartAdd(w http.ResponseWriter, r *http.Request) {
	productID := parseUint(r.FormValue("product_id"))
	qty := parseInt(r.FormValue("quantity"))
	if qty < 1 {
		qty = 1
	}
	label := sanitizeLabel(r.FormValue("label"))

	var p models.Product
	err := s.db.WithContext(r.Context()).
		Where("id = ? AND is_active = ?", productID, true).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if isHTMX(r) {
			http.Error(w, "Buchet inexistent", http.StatusNotFound)
			return
		}
		auth.Flash(r.Context(), s.sm, "Buchetul nu există.")
		http.Redirect(w, r, "/catalog", http.StatusSeeOther)
		return
	}
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la adăugarea în coș")
		return
	}
	if p.Stock <= 0 {
		if isHTMX(r) {
			http.Error(w, "Stoc epuizat", http.StatusConflict)
			return
		}
		auth.Flash(r.Context(), s.sm, "Buchetul este epuizat.")
		http.Redirect(w, r, "/produs/"+p.Slug, http.StatusSeeOther)
		return
	}

	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la coș")
		return
	}
	if err := s.upsertCartItem(cart, &p, qty, label); err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la adăugarea în coș")
		return
	}

	if isHTMX(r) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = views.CartCount(s.cartCount(r)).Render(r.Context(), w)
		return
	}
	auth.Flash(r.Context(), s.sm, "Buchetul a fost adăugat în coș.")
	http.Redirect(w, r, "/cos", http.StatusSeeOther)
}

func (s *Server) cartQuantity(w http.ResponseWriter, r *http.Request) {
	productID := parseUint(r.FormValue("product_id"))
	qty := parseInt(r.FormValue("quantity"))

	var p models.Product
	if err := s.db.WithContext(r.Context()).First(&p, productID).Error; err != nil {
		http.Error(w, "Buchet inexistent", http.StatusNotFound)
		return
	}
	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la coș")
		return
	}
	if err := s.setCartItemQty(cart, &p, qty); err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la actualizarea coșului")
		return
	}

	s.respondCart(w, r)
}

func (s *Server) cartRemove(w http.ResponseWriter, r *http.Request) {
	productID := parseUint(r.FormValue("product_id"))
	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la coș")
		return
	}
	if err := s.removeCartItem(cart, productID); err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la ștergerea din coș")
		return
	}
	s.respondCart(w, r)
}

// cartLabel stores the optional per-bouquet kraft tag text.
func (s *Server) cartLabel(w http.ResponseWriter, r *http.Request) {
	productID := parseUint(r.FormValue("product_id"))
	label := sanitizeLabel(r.FormValue("label"))

	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la coș")
		return
	}
	res := s.db.Model(&models.CartItem{}).
		Where("cart_id = ? AND product_id = ?", cart.ID, productID).
		Update("label", label)
	if res.Error != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la salvarea etichetei")
		return
	}
	s.respondCart(w, r)
}

func (s *Server) respondCart(w http.ResponseWriter, r *http.Request) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/cos", http.StatusSeeOther)
		return
	}
	cart, err := s.currentCart(r)
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la coș")
		return
	}
	d := s.pageData(r)
	d.Title = "Coș · PetalStudio"
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = views.CartUpdate(d, cart).Render(r.Context(), w)
}
