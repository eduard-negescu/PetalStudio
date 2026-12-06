package handlers

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"petalstudio/internal/assets"
	appmw "petalstudio/internal/middleware"
)

// Routes builds the full HTTP router.
func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(s.logRequests)
	r.Use(chimw.Recoverer)
	r.Use(s.sm.LoadAndSave)
	r.Use(appmw.LoadUser(s.db, s.sm))
	r.Use(appmw.CSRF(s.sm))

	sub, _ := fs.Sub(assets.FS, ".")
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))

	r.Get("/healthz", s.healthz)
	r.Get("/", s.home)
	r.Get("/catalog", s.catalog)
	r.Get("/produs/{slug}", s.productDetail)

	r.Get("/cos", s.cartPage)
	r.Post("/cos/adauga", s.cartAdd)
	r.Post("/cos/cantitate", s.cartQuantity)
	r.Post("/cos/sterge", s.cartRemove)
	r.Post("/cos/eticheta", s.cartLabel)

	r.Get("/cont/login", s.loginPage)
	r.Post("/cont/login", s.loginPost)
	r.Get("/cont/register", s.registerPage)
	r.Post("/cont/register", s.registerPost)
	r.Post("/cont/logout", s.logout)
	r.Get("/auth/github", s.githubStart)
	r.Get("/auth/github/callback", s.githubCallback)

	r.Post("/webhooks/stripe", s.stripeWebhook)

	r.Group(func(pr chi.Router) {
		pr.Use(appmw.RequireAuth)
		pr.Get("/cont", s.account)
		pr.Get("/cont/comenzi", s.orders)
		pr.Get("/checkout", s.checkoutPage)
		pr.Post("/checkout", s.checkoutPost)
		pr.Get("/comanda/{numar}", s.orderPage)
		pr.Get("/comanda/{numar}/succes", s.orderSuccess)
		pr.Get("/ws", s.websocket)
	})

	r.Group(func(pr chi.Router) {
		pr.Use(appmw.RequireAdmin)
		pr.Get("/admin", s.adminDashboard)
		pr.Get("/admin/produse", s.adminProducts)
		pr.Get("/admin/produse/nou", s.adminProductNew)
		pr.Post("/admin/produse/nou", s.adminProductCreate)
		pr.Get("/admin/produse/{id}", s.adminProductEdit)
		pr.Post("/admin/produse/{id}", s.adminProductUpdate)
		pr.Post("/admin/produse/{id}/sterge", s.adminProductDelete)
		pr.Get("/admin/categorii", s.adminCategories)
		pr.Get("/admin/categorii/nou", s.adminCategoryNew)
		pr.Post("/admin/categorii/nou", s.adminCategoryCreate)
		pr.Get("/admin/categorii/{id}", s.adminCategoryEdit)
		pr.Post("/admin/categorii/{id}", s.adminCategoryUpdate)
		pr.Post("/admin/categorii/{id}/sterge", s.adminCategoryDelete)
		pr.Get("/admin/comenzi", s.adminOrders)
		pr.Get("/admin/comenzi/{numar}", s.adminOrder)
		pr.Post("/admin/comenzi/{numar}/status", s.adminOrderStatus)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		s.errorPage(w, r, http.StatusNotFound, "Pagina nu a fost găsită")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		s.errorPage(w, r, http.StatusMethodNotAllowed, "Metodă nepermisă")
	})

	return r
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"bytes", ww.BytesWritten(),
			"dur", time.Since(start).Round(time.Millisecond).String(),
			"req_id", chimw.GetReqID(r.Context()),
		)
	})
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	sqlDB, err := s.db.DB()
	if err != nil {
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}
	if err := sqlDB.PingContext(r.Context()); err != nil {
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
