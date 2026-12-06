package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"petalstudio/internal/models"
	"petalstudio/internal/views"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	var featured []models.Product
	if err := s.db.WithContext(r.Context()).
		Preload("Category").
		Where("is_active = ?", true).
		Order("created_at DESC").
		Limit(4).
		Find(&featured).Error; err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea catalogului")
		return
	}

	d := s.pageData(r)
	d.Title = "PetalStudio · buchete de sezon cu livrare și bilet"
	s.render(w, r, http.StatusOK, views.HomePage(d, views.HomeData{
		Categories: s.categoriesWithCounts(r),
		Featured:   featured,
	}))
}

func (s *Server) categoriesWithCounts(r *http.Request) []views.CategoryWithCount {
	var cats []models.Category
	s.db.WithContext(r.Context()).Order("name ASC").Find(&cats)

	type countRow struct {
		CategoryID uint
		N          int64
	}
	var rows []countRow
	s.db.WithContext(r.Context()).Model(&models.Product{}).
		Select("category_id, COUNT(*) AS n").
		Where("is_active = ?", true).
		Group("category_id").
		Scan(&rows)
	counts := make(map[uint]int64, len(rows))
	for _, row := range rows {
		counts[row.CategoryID] = row.N
	}

	out := make([]views.CategoryWithCount, 0, len(cats))
	for _, c := range cats {
		out = append(out, views.CategoryWithCount{Category: c, Count: counts[c.ID]})
	}
	return out
}

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	catSlug := strings.TrimSpace(q.Get("cat"))
	if catSlug == "" {
		catSlug = strings.TrimSpace(q.Get("occ"))
	}
	search := strings.TrimSpace(q.Get("q"))
	minStr := strings.TrimSpace(q.Get("min"))
	maxStr := strings.TrimSpace(q.Get("max"))
	sortBy := strings.TrimSpace(q.Get("sort"))

	query := s.db.WithContext(r.Context()).Model(&models.Product{}).
		Preload("Category").
		Where("is_active = ?", true)

	if catSlug != "" {
		var cat models.Category
		if err := s.db.WithContext(r.Context()).Where("slug = ?", catSlug).First(&cat).Error; err == nil {
			query = query.Where("category_id = ?", cat.ID)
		} else {
			query = query.Where("1 = 0")
		}
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", like, like)
	}
	if v, err := strconv.ParseFloat(minStr, 64); err == nil && minStr != "" {
		query = query.Where("price_bani >= ?", int64(v*100))
	}
	if v, err := strconv.ParseFloat(maxStr, 64); err == nil && maxStr != "" {
		query = query.Where("price_bani <= ?", int64(v*100))
	}

	switch sortBy {
	case "price_asc":
		query = query.Order("price_bani ASC")
	case "price_desc":
		query = query.Order("price_bani DESC")
	case "name":
		query = query.Order("name ASC")
	default:
		query = query.Order("created_at DESC")
	}

	var products []models.Product
	if err := query.Find(&products).Error; err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea catalogului")
		return
	}

	var cats []models.Category
	s.db.WithContext(r.Context()).Order("name ASC").Find(&cats)

	d := s.pageData(r)
	d.Title = "Catalog · PetalStudio"
	s.render(w, r, http.StatusOK, views.CatalogPage(d, views.CatalogData{
		Products:   products,
		Categories: cats,
		Selected:   catSlug,
		Search:     search,
		Min:        minStr,
		Max:        maxStr,
		Sort:       sortBy,
	}))
}

func (s *Server) productDetail(w http.ResponseWriter, r *http.Request) {
	slug := s.param(r, "slug")
	var p models.Product
	err := s.db.WithContext(r.Context()).
		Preload("Category").
		Where("slug = ? AND is_active = ?", slug, true).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.errorPage(w, r, http.StatusNotFound, "Buchetul nu există")
		return
	}
	if err != nil {
		s.errorPage(w, r, http.StatusInternalServerError, "Eroare la încărcarea buchetului")
		return
	}

	var related []models.Product
	rq := s.db.WithContext(r.Context()).
		Preload("Category").
		Where("is_active = ? AND id <> ?", true, p.ID)
	if p.CategoryID != 0 {
		rq = rq.Where("category_id = ?", p.CategoryID)
	}
	rq.Order("created_at DESC").Limit(3).Find(&related)

	d := s.pageData(r)
	d.Title = p.Name + " · PetalStudio"
	s.render(w, r, http.StatusOK, views.ProductPage(d, views.ProductData{
		Product: p,
		Related: related,
	}))
}
