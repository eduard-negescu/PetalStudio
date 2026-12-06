package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	var stats views.AdminStats
	s.db.WithContext(r.Context()).Model(&models.Order{}).Count(&stats.Orders)
	s.db.WithContext(r.Context()).Model(&models.Order{}).
		Where("status = ?", models.OrderStatusPending).Count(&stats.Pending)
	s.db.WithContext(r.Context()).Model(&models.Product{}).Count(&stats.Products)
	s.db.WithContext(r.Context()).Model(&models.Order{}).
		Where("payment_status = ?", models.PaymentPaid).
		Select("COALESCE(SUM(total_bani),0)").Scan(&stats.Revenue)

	var recent []models.Order
	s.db.WithContext(r.Context()).Preload("User").
		Order("created_at DESC").Limit(5).Find(&recent)

	var notes []models.Notification
	s.db.WithContext(r.Context()).Where("user_id IS NULL").
		Order("created_at DESC").Limit(10).Find(&notes)

	d := s.pageData(r)
	d.Title = "Admin · PetalStudio"
	s.render(w, r, http.StatusOK, views.AdminDashboardPage(d, views.AdminDashboardData{
		Stats:         stats,
		RecentOrders:  recent,
		Notifications: notes,
	}))
}

func (s *Server) adminProducts(w http.ResponseWriter, r *http.Request) {
	var products []models.Product
	s.db.WithContext(r.Context()).Preload("Category").
		Order("id DESC").Find(&products)
	var cats []models.Category
	s.db.WithContext(r.Context()).Order("name ASC").Find(&cats)

	d := s.pageData(r)
	d.Title = "Buchete · Admin PetalStudio"
	s.render(w, r, http.StatusOK, views.AdminProductsPage(d, views.AdminProductsData{
		Products:   products,
		Categories: cats,
	}))
}

func (s *Server) adminProductNew(w http.ResponseWriter, r *http.Request) {
	s.renderProductForm(w, r, &models.Product{IsActive: true}, "new", "", http.StatusOK)
}

func (s *Server) adminProductCreate(w http.ResponseWriter, r *http.Request) {
	p, err := parseProductForm(r)
	if err != nil {
		s.renderProductForm(w, r, p, "new", err.Error(), http.StatusOK)
		return
	}
	p.Slug = uniqueSlug(s.db.WithContext(r.Context()), &models.Product{}, p.Slug, 0)
	if err := s.db.WithContext(r.Context()).Create(p).Error; err != nil {
		s.renderProductForm(w, r, p, "new", "Buchetul nu a putut fi salvat.", http.StatusOK)
		return
	}
	auth.Flash(r.Context(), s.sm, "Buchetul a fost adăugat.")
	http.Redirect(w, r, "/admin/produse", http.StatusSeeOther)
}

func (s *Server) adminProductEdit(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	if err := s.db.WithContext(r.Context()).First(&p, parseUint(s.param(r, "id"))).Error; err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Buchetul nu există")
		return
	}
	s.renderProductForm(w, r, &p, "edit", "", http.StatusOK)
}

func (s *Server) adminProductUpdate(w http.ResponseWriter, r *http.Request) {
	id := parseUint(s.param(r, "id"))
	var existing models.Product
	if err := s.db.WithContext(r.Context()).First(&existing, id).Error; err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Buchetul nu există")
		return
	}

	p, err := parseProductForm(r)
	p.ID = id
	if err != nil {
		s.renderProductForm(w, r, p, "edit", err.Error(), http.StatusOK)
		return
	}
	p.Slug = uniqueSlug(s.db.WithContext(r.Context()), &models.Product{}, p.Slug, id)
	p.CreatedAt = existing.CreatedAt

	if err := s.db.WithContext(r.Context()).Save(p).Error; err != nil {
		s.renderProductForm(w, r, p, "edit", "Buchetul nu a putut fi salvat.", http.StatusOK)
		return
	}
	auth.Flash(r.Context(), s.sm, "Buchetul a fost actualizat.")
	http.Redirect(w, r, "/admin/produse", http.StatusSeeOther)
}

func (s *Server) adminProductDelete(w http.ResponseWriter, r *http.Request) {
	id := parseUint(s.param(r, "id"))

	var used int64
	s.db.WithContext(r.Context()).Model(&models.OrderItem{}).Where("product_id = ?", id).Count(&used)
	if used > 0 {
		s.db.WithContext(r.Context()).Model(&models.Product{}).Where("id = ?", id).Update("is_active", false)
		auth.Flash(r.Context(), s.sm, "Buchetul apare în comenzi, așa că a fost dezactivat în loc de șters.")
		http.Redirect(w, r, "/admin/produse", http.StatusSeeOther)
		return
	}

	err := s.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("product_id = ?", id).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Product{}, id).Error
	})
	if err != nil {
		auth.Flash(r.Context(), s.sm, "Buchetul nu a putut fi șters.")
	} else {
		auth.Flash(r.Context(), s.sm, "Buchetul a fost șters.")
	}
	http.Redirect(w, r, "/admin/produse", http.StatusSeeOther)
}

func (s *Server) renderProductForm(w http.ResponseWriter, r *http.Request, p *models.Product, action, errMsg string, status int) {
	var cats []models.Category
	s.db.WithContext(r.Context()).Order("name ASC").Find(&cats)
	actionURL := "/admin/produse/nou"
	if p.ID != 0 {
		actionURL = "/admin/produse/" + strconv.FormatUint(uint64(p.ID), 10)
	}
	d := s.pageData(r)
	d.Title = "Buchet · Admin PetalStudio"
	s.render(w, r, status, views.AdminProductFormPage(d, views.AdminProductFormData{
		Product:    p,
		Categories: cats,
		Error:      errMsg,
		Action:     action,
		ActionURL:  actionURL,
	}))
}

func parseProductForm(r *http.Request) (*models.Product, error) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		return &models.Product{IsActive: true}, errors.New("Numele buchetului este obligatoriu.")
	}
	price, err := parsePriceBani(r.FormValue("price"))
	if err != nil {
		return &models.Product{Name: name, IsActive: true}, errors.New("Prețul introdus nu este valid.")
	}
	stock := parseInt(r.FormValue("stock"))
	if stock < 0 {
		stock = 0
	}
	slug := slugify(strings.TrimSpace(r.FormValue("slug")))
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		slug = "buchet"
	}
	categoryID := parseUint(r.FormValue("category_id"))

	return &models.Product{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(r.FormValue("description")),
		PriceBani:   price,
		Stock:       stock,
		CategoryID:  categoryID,
		ImageURL:    strings.TrimSpace(r.FormValue("image_url")),
		IsActive:    r.FormValue("is_active") == "1",
	}, nil
}

func (s *Server) adminCategories(w http.ResponseWriter, r *http.Request) {
	d := s.pageData(r)
	d.Title = "Ocazii · Admin PetalStudio"
	s.render(w, r, http.StatusOK, views.AdminCategoriesPage(d, views.AdminCategoriesData{
		Categories: s.categoriesWithCounts(r),
	}))
}

func (s *Server) adminCategoryNew(w http.ResponseWriter, r *http.Request) {
	s.renderCategoryForm(w, r, &models.Category{}, "new", "", http.StatusOK)
}

func (s *Server) adminCategoryCreate(w http.ResponseWriter, r *http.Request) {
	c, err := parseCategoryForm(r)
	if err != nil {
		s.renderCategoryForm(w, r, c, "new", err.Error(), http.StatusOK)
		return
	}
	c.Slug = uniqueSlug(s.db.WithContext(r.Context()), &models.Category{}, c.Slug, 0)
	if err := s.db.WithContext(r.Context()).Create(c).Error; err != nil {
		s.renderCategoryForm(w, r, c, "new", "Ocazia nu a putut fi salvată.", http.StatusOK)
		return
	}
	auth.Flash(r.Context(), s.sm, "Ocazia a fost adăugată.")
	http.Redirect(w, r, "/admin/categorii", http.StatusSeeOther)
}

func (s *Server) adminCategoryEdit(w http.ResponseWriter, r *http.Request) {
	var c models.Category
	if err := s.db.WithContext(r.Context()).First(&c, parseUint(s.param(r, "id"))).Error; err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Ocazia nu există")
		return
	}
	s.renderCategoryForm(w, r, &c, "edit", "", http.StatusOK)
}

func (s *Server) adminCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	id := parseUint(s.param(r, "id"))
	var existing models.Category
	if err := s.db.WithContext(r.Context()).First(&existing, id).Error; err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Ocazia nu există")
		return
	}
	c, err := parseCategoryForm(r)
	c.ID = id
	if err != nil {
		s.renderCategoryForm(w, r, c, "edit", err.Error(), http.StatusOK)
		return
	}
	c.Slug = uniqueSlug(s.db.WithContext(r.Context()), &models.Category{}, c.Slug, id)
	c.CreatedAt = existing.CreatedAt
	if err := s.db.WithContext(r.Context()).Save(c).Error; err != nil {
		s.renderCategoryForm(w, r, c, "edit", "Ocazia nu a putut fi salvată.", http.StatusOK)
		return
	}
	auth.Flash(r.Context(), s.sm, "Ocazia a fost actualizată.")
	http.Redirect(w, r, "/admin/categorii", http.StatusSeeOther)
}

func (s *Server) adminCategoryDelete(w http.ResponseWriter, r *http.Request) {
	id := parseUint(s.param(r, "id"))
	var used int64
	s.db.WithContext(r.Context()).Model(&models.Product{}).Where("category_id = ?", id).Count(&used)
	if used > 0 {
		auth.Flash(r.Context(), s.sm, "Ocazia are buchete; mută-le mai întâi în altă ocazie.")
		http.Redirect(w, r, "/admin/categorii", http.StatusSeeOther)
		return
	}
	if err := s.db.WithContext(r.Context()).Delete(&models.Category{}, id).Error; err != nil {
		auth.Flash(r.Context(), s.sm, "Ocazia nu a putut fi ștearsă.")
	} else {
		auth.Flash(r.Context(), s.sm, "Ocazia a fost ștearsă.")
	}
	http.Redirect(w, r, "/admin/categorii", http.StatusSeeOther)
}

func (s *Server) renderCategoryForm(w http.ResponseWriter, r *http.Request, c *models.Category, action, errMsg string, status int) {
	actionURL := "/admin/categorii/nou"
	if c.ID != 0 {
		actionURL = "/admin/categorii/" + strconv.FormatUint(uint64(c.ID), 10)
	}
	d := s.pageData(r)
	d.Title = "Categorie · Admin PetalStudio"
	s.render(w, r, status, views.AdminCategoryFormPage(d, views.AdminCategoryFormData{
		Category:  c,
		Error:     errMsg,
		Action:    action,
		ActionURL: actionURL,
	}))
}

func parseCategoryForm(r *http.Request) (*models.Category, error) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		return &models.Category{}, errors.New("Numele categoriei este obligatoriu.")
	}
	slug := slugify(strings.TrimSpace(r.FormValue("slug")))
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		slug = "categorie"
	}
	return &models.Category{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(r.FormValue("description")),
	}, nil
}

func (s *Server) adminOrders(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	q := s.db.WithContext(r.Context()).Preload("User")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var orders []models.Order
	q.Order("created_at DESC").Find(&orders)

	d := s.pageData(r)
	d.Title = "Comenzi · Admin PetalStudio"
	s.render(w, r, http.StatusOK, views.AdminOrdersPage(d, views.AdminOrdersData{
		Orders:   orders,
		Selected: status,
	}))
}

func (s *Server) adminOrder(w http.ResponseWriter, r *http.Request) {
	o, err := s.orderByNumber(r.Context(), s.param(r, "numar"))
	if err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Comanda nu există")
		return
	}
	d := s.pageData(r)
	d.Title = "Comanda " + o.OrderNumber + " · Admin"
	s.render(w, r, http.StatusOK, views.AdminOrderPage(d, views.AdminOrderData{Order: o}))
}

func (s *Server) adminOrderStatus(w http.ResponseWriter, r *http.Request) {
	o, err := s.orderByNumber(r.Context(), s.param(r, "numar"))
	if err != nil {
		s.errorPage(w, r, http.StatusNotFound, "Comanda nu există")
		return
	}

	next := models.OrderStatus(strings.TrimSpace(r.FormValue("status")))
	valid := false
	for _, st := range models.OrderStatuses {
		if st == next {
			valid = true
			break
		}
	}
	if !valid || !o.CanTransitionTo(next) {
		s.renderAdminOrder(w, r, o, "Tranziția de status nu este permisă.", http.StatusBadRequest)
		return
	}

	prev := o.Status
	if err := s.db.WithContext(r.Context()).Model(o).Update("status", next).Error; err != nil {
		s.renderAdminOrder(w, r, o, "Statusul nu a putut fi actualizat.", http.StatusInternalServerError)
		return
	}
	o.Status = next

	if next == models.OrderStatusCancelled && prev != models.OrderStatusCancelled {
		for _, it := range o.Items {
			if it.ProductID == 0 {
				continue
			}
			s.db.WithContext(r.Context()).Model(&models.Product{}).
				Where("id = ?", it.ProductID).
				UpdateColumn("stock", gorm.Expr("stock + ?", it.Quantity))
		}
	}

	msg := fmt.Sprintf("Comanda %s are acum statusul „%s”.", o.OrderNumber, models.OrderStatusLabel(next))
	s.notifyUser(r.Context(), o.UserID, "order_status", msg, o)
	s.hub.Publish("admin", wsOrderEvent("order_status", o))

	auth.Flash(r.Context(), s.sm, "Statusul comenzii a fost actualizat.")
	http.Redirect(w, r, "/admin/comenzi/"+o.OrderNumber, http.StatusSeeOther)
}

func (s *Server) renderAdminOrder(w http.ResponseWriter, r *http.Request, o *models.Order, errMsg string, status int) {
	d := s.pageData(r)
	d.Title = "Comanda " + o.OrderNumber + " · Admin"
	s.render(w, r, status, views.AdminOrderPage(d, views.AdminOrderData{Order: o, Error: errMsg}))
}

func parsePriceBani(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, errors.New("preț lipsă")
	}
	switch {
	case strings.Contains(s, ","):
		// Romanian format: dots are thousands, comma is decimal.
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	case strings.Count(s, ".") == 1:
		parts := strings.SplitN(s, ".", 2)
		if len(parts[1]) > 2 {
			// A single dot with three+ trailing digits is a thousands separator.
			s = strings.ReplaceAll(s, ".", "")
		}
	default:
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, errors.New("preț negativ")
	}
	return int64(math.Round(v * 100)), nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	repl := strings.NewReplacer(
		"ă", "a", "â", "a", "î", "i", "ș", "s", "ş", "s", "ț", "t", "ţ", "t",
	)
	s = repl.Replace(s)
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	return out
}

// uniqueSlug appends a numeric suffix until the slug is free.
func uniqueSlug(db *gorm.DB, model any, slug string, excludeID uint) string {
	base := slug
	for i := 1; i < 1000; i++ {
		var count int64
		q := db.Model(model).Where("slug = ?", slug)
		if excludeID != 0 {
			q = q.Where("id <> ?", excludeID)
		}
		if err := q.Count(&count).Error; err != nil {
			slog.Error("unique slug", "err", err)
			return slug
		}
		if count == 0 {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i+1)
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
}
