package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"petalstudio/internal/auth"
	"petalstudio/internal/config"
	"petalstudio/internal/middleware"
	"petalstudio/internal/models"
	"petalstudio/internal/payments"
	"petalstudio/internal/views"
	"petalstudio/internal/ws"
)

// Server bundles the dependencies shared by all HTTP handlers.
type Server struct {
	cfg   config.Config
	db    *gorm.DB
	sm    *scs.SessionManager
	oauth *auth.GitHubProvider
	pay   *payments.Client
	hub   *ws.Hub
}

// New constructs a Server. The WebSocket hub's authorizer is wired here so it
// can consult the database for order ownership.
func New(cfg config.Config, db *gorm.DB, sm *scs.SessionManager, oauth *auth.GitHubProvider, pay *payments.Client) *Server {
	s := &Server{cfg: cfg, db: db, sm: sm, oauth: oauth, pay: pay}
	s.hub = ws.NewHub(s.authorizeTopic)
	return s
}

// Hub exposes the WebSocket hub (used by main for graceful shutdown).
func (s *Server) Hub() *ws.Hub { return s.hub }

// render writes a templ component with an HTML content type.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		slog.Error("render", "err", err, "path", r.URL.Path)
	}
}

// pageData assembles the shared layout data for the current request.
func (s *Server) pageData(r *http.Request) views.PageData {
	return views.PageData{
		User:      middleware.User(r.Context()),
		CSRF:      middleware.Token(r.Context()),
		Flash:     auth.PopFlash(r.Context(), s.sm),
		CartCount: s.cartCount(r),
		Path:      r.URL.Path,
	}
}

// errorPage renders the styled error page.
func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, code int, msg string) {
	d := s.pageData(r)
	d.Title = "Eroare · PetalStudio"
	s.render(w, r, code, views.ErrorPage(d, views.ErrorData{Code: code, Message: msg}))
}

// currentCart returns the cart for the authenticated user or anonymous
// session, creating one when necessary.
func (s *Server) currentCart(r *http.Request) (*models.Cart, error) {
	if u := middleware.User(r.Context()); u != nil {
		return s.cartForUser(r.Context(), u.ID)
	}
	key, err := s.ensureCartKey(r)
	if err != nil {
		return nil, err
	}
	return s.cartForSession(r.Context(), key)
}

func (s *Server) cartForUser(ctx context.Context, userID uint) (*models.Cart, error) {
	return s.loadOrCreateCart(ctx, "user_id = ?", []any{userID}, &models.Cart{UserID: &userID, SessionKey: "user:" + strconv.FormatUint(uint64(userID), 10)})
}

func (s *Server) cartForSession(ctx context.Context, key string) (*models.Cart, error) {
	return s.loadOrCreateCart(ctx, "session_key = ?", []any{key}, &models.Cart{SessionKey: key})
}

func (s *Server) loadOrCreateCart(ctx context.Context, query string, args []any, seed *models.Cart) (*models.Cart, error) {
	var cart models.Cart
	err := s.db.WithContext(ctx).
		Preload("Items.Product.Category").
		Where(query, args...).
		First(&cart).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := s.db.WithContext(ctx).Create(seed).Error; err != nil {
			return nil, err
		}
		return seed, nil
	}
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (s *Server) cartCount(r *http.Request) int64 {
	if u := middleware.User(r.Context()); u != nil {
		return s.cartCountWhere("carts.user_id = ?", u.ID)
	}
	key := s.sm.GetString(r.Context(), auth.KeyCartKey)
	if key == "" {
		return 0
	}
	return s.cartCountWhere("carts.session_key = ?", key)
}

func (s *Server) cartCountWhere(where string, arg any) int64 {
	var n int64
	s.db.Table("cart_items").
		Joins("JOIN carts ON carts.id = cart_items.cart_id").
		Where(where, arg).
		Select("COALESCE(SUM(cart_items.quantity),0)").
		Scan(&n)
	return n
}

func (s *Server) ensureCartKey(r *http.Request) (string, error) {
	key := s.sm.GetString(r.Context(), auth.KeyCartKey)
	if key != "" {
		return key, nil
	}
	key, err := auth.RandomToken(24)
	if err != nil {
		return "", err
	}
	s.sm.Put(r.Context(), auth.KeyCartKey, key)
	return key, nil
}

// mergeCarts moves an anonymous session cart into the user's cart after login.
func (s *Server) mergeCarts(ctx context.Context, userID uint, sessionKey string) {
	if sessionKey == "" {
		return
	}
	var anon models.Cart
	if err := s.db.WithContext(ctx).Preload("Items").Where("session_key = ?", sessionKey).First(&anon).Error; err != nil {
		return
	}
	if len(anon.Items) == 0 {
		return
	}

	userCart, err := s.cartForUser(ctx, userID)
	if err != nil {
		return
	}
	for i := range anon.Items {
		it := anon.Items[i]
		var p models.Product
		if err := s.db.WithContext(ctx).First(&p, it.ProductID).Error; err != nil {
			continue
		}
		if err := s.upsertCartItem(userCart, &p, it.Quantity, it.Label); err != nil {
			slog.Error("merge cart item", "err", err)
		}
	}
	s.db.WithContext(ctx).Where("cart_id = ?", anon.ID).Delete(&models.CartItem{})
	s.db.WithContext(ctx).Delete(&models.Cart{}, anon.ID)
}

// upsertCartItem adds quantity to a cart, clamping to available stock. A
// non-empty label updates the bouquet's kraft tag text.
func (s *Server) upsertCartItem(cart *models.Cart, product *models.Product, qty int, label string) error {
	if qty < 1 {
		qty = 1
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var item models.CartItem
		err := tx.Where("cart_id = ? AND product_id = ?", cart.ID, product.ID).First(&item).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if qty > product.Stock {
				qty = product.Stock
			}
			if qty < 1 {
				return nil
			}
			return tx.Create(&models.CartItem{CartID: cart.ID, ProductID: product.ID, Quantity: qty, Label: label}).Error
		case err != nil:
			return err
		default:
			next := item.Quantity + qty
			if next > product.Stock {
				next = product.Stock
			}
			if next < 1 {
				return tx.Delete(&item).Error
			}
			updates := map[string]any{"quantity": next}
			if label != "" {
				updates["label"] = label
			}
			return tx.Model(&item).Updates(updates).Error
		}
	})
}

// removeCartItem deletes a product line from a cart.
func (s *Server) removeCartItem(cart *models.Cart, productID uint) error {
	return s.db.Where("cart_id = ? AND product_id = ?", cart.ID, productID).
		Delete(&models.CartItem{}).Error
}

// setCartItemQty sets an absolute quantity, removing the line at <= 0.
func (s *Server) setCartItemQty(cart *models.Cart, product *models.Product, qty int) error {
	if qty <= 0 {
		return s.removeCartItem(cart, product.ID)
	}
	if qty > product.Stock {
		qty = product.Stock
	}
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_id"}, {Name: "product_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity"}),
	}).Create(&models.CartItem{CartID: cart.ID, ProductID: product.ID, Quantity: qty}).Error
}

func parseUint(s string) uint {
	n, _ := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	return uint(n)
}

func parseInt(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// sanitizeLabel normalizes a custom kraft-tag line to a short single line.
func sanitizeLabel(s string) string {
	s = strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	r := []rune(s)
	if len(r) > 60 {
		r = r[:60]
	}
	return string(r)
}

// safeNext sanitizes a post-login redirect target.
func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return "/"
	}
	return next
}

// isHTMX reports whether the request came from HTMX.
func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

// orderByNumber loads an order by its public number with items preloaded.
func (s *Server) orderByNumber(ctx context.Context, number string) (*models.Order, error) {
	var o models.Order
	err := s.db.WithContext(ctx).
		Preload("Items").
		Preload("User").
		Where("order_number = ?", number).
		First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// canViewOrder reports whether the user may see the order.
func canViewOrder(u *models.User, o *models.Order) bool {
	if u == nil || o == nil {
		return false
	}
	return u.IsAdmin() || o.UserID == u.ID
}

// param returns a named URL parameter.
func (s *Server) param(r *http.Request, name string) string {
	return chi.URLParam(r, name)
}
