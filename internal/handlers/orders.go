package handlers

import (
	"net/http"

	"petalstudio/internal/middleware"
	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

func (s *Server) account(w http.ResponseWriter, r *http.Request) {
	u := middleware.User(r.Context())
	var orders []models.Order
	s.db.WithContext(r.Context()).
		Preload("Items").
		Where("user_id = ?", u.ID).
		Order("created_at DESC").
		Limit(5).
		Find(&orders)

	d := s.pageData(r)
	d.Title = "Cont · PetalStudio"
	s.render(w, r, http.StatusOK, views.AccountPage(d, views.AccountData{Orders: orders}))
}

func (s *Server) orders(w http.ResponseWriter, r *http.Request) {
	u := middleware.User(r.Context())
	var orders []models.Order
	s.db.WithContext(r.Context()).
		Preload("Items").
		Where("user_id = ?", u.ID).
		Order("created_at DESC").
		Find(&orders)

	d := s.pageData(r)
	d.Title = "Comenzile mele · PetalStudio"
	s.render(w, r, http.StatusOK, views.OrdersPage(d, views.AccountData{Orders: orders}))
}

func (s *Server) orderPage(w http.ResponseWriter, r *http.Request) {
	o, err := s.orderByNumber(r.Context(), s.param(r, "numar"))
	if err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Comanda nu există")
		return
	}
	if !canViewOrder(middleware.User(r.Context()), o) {
		s.errorPage(w, r, http.StatusForbidden, "Nu ai acces la această comandă")
		return
	}
	d := s.pageData(r)
	d.Title = "Comanda " + o.OrderNumber + " · PetalStudio"
	s.render(w, r, http.StatusOK, views.OrderPage(d, views.OrderData{Order: o}))
}

func (s *Server) orderSuccess(w http.ResponseWriter, r *http.Request) {
	o, err := s.orderByNumber(r.Context(), s.param(r, "numar"))
	if err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Comanda nu există")
		return
	}
	if !canViewOrder(middleware.User(r.Context()), o) {
		s.errorPage(w, r, http.StatusForbidden, "Nu ai acces la această comandă")
		return
	}
	d := s.pageData(r)
	d.Title = "Comandă înregistrată · PetalStudio"
	s.render(w, r, http.StatusOK, views.OrderSuccessPage(d, views.OrderData{Order: o}))
}
