package views

import (
	"strconv"
	"strings"
	"time"

	"petalstudio/internal/models"
)

// PageData is shared by every page (header, cart badge, flash, CSRF).
type PageData struct {
	Title      string
	User       *models.User
	CSRF       string
	Flash      string
	FlashError bool
	CartCount  int64
	Path       string
}

// LoggedIn reports whether a user is authenticated.
func (d PageData) LoggedIn() bool { return d.User != nil }

// IsAdmin reports whether the current user is an administrator.
func (d PageData) IsAdmin() bool { return d.User != nil && d.User.IsAdmin() }

// Active reports whether a navigation prefix matches the current path.
func (d PageData) Active(prefix string) bool {
	if prefix == "/" {
		return d.Path == "/"
	}
	return d.Path == prefix || strings.HasPrefix(d.Path, prefix+"/")
}

// CategoryWithCount is a category with its number of active products.
type CategoryWithCount struct {
	models.Category
	Count int64
}

// HomeData feeds the landing page.
type HomeData struct {
	Categories []CategoryWithCount
	Featured   []models.Product
}

// CatalogData feeds the catalog listing.
type CatalogData struct {
	Products   []models.Product
	Categories []models.Category
	Selected   string
	Search     string
	Min        string
	Max        string
	Sort       string
}

// ProductData feeds a product detail page.
type ProductData struct {
	Product models.Product
	Related []models.Product
}

// CartPageData feeds the cart page.
type CartPageData struct {
	Cart *models.Cart
}

// CheckoutForm holds submitted delivery fields.
type CheckoutForm struct {
	RecipientName   string
	RecipientPhone  string
	DeliveryAddress string
	DeliveryCity    string
	DeliveryDate    string
	CardMessage     string
	Notes           string
}

// CheckoutData feeds the checkout page.
type CheckoutData struct {
	Cart    *models.Cart
	Form    CheckoutForm
	Error   string
	MinDate string
}

// OrderData feeds order success and tracking pages.
type OrderData struct {
	Order *models.Order
}

// AccountData feeds the customer account page.
type AccountData struct {
	Orders []models.Order
}

// AuthData feeds login and register pages.
type AuthData struct {
	Next         string
	Error        string
	Email        string
	FullName     string
	OAuthEnabled bool
}

// ErrorData feeds the error page.
type ErrorData struct {
	Code    int
	Message string
}

// AdminStats are the dashboard counters.
type AdminStats struct {
	Orders   int64
	Pending  int64
	Products int64
	Revenue  int64
}

// AdminDashboardData feeds the admin dashboard.
type AdminDashboardData struct {
	Stats         AdminStats
	RecentOrders  []models.Order
	Notifications []models.Notification
}

// AdminProductsData feeds the admin product list.
type AdminProductsData struct {
	Products   []models.Product
	Categories []models.Category
}

// AdminProductFormData feeds create/edit product forms.
type AdminProductFormData struct {
	Product    *models.Product
	Categories []models.Category
	Error      string
	Action     string
	ActionURL  string
}

// AdminCategoriesData feeds the admin category list.
type AdminCategoriesData struct {
	Categories []CategoryWithCount
}

// AdminCategoryFormData feeds create/edit category forms.
type AdminCategoryFormData struct {
	Category  *models.Category
	Error     string
	Action    string
	ActionURL string
}

// AdminOrdersData feeds the admin order list.
type AdminOrdersData struct {
	Orders   []models.Order
	Selected string
}

// AdminOrderData feeds the admin single-order page.
type AdminOrderData struct {
	Order *models.Order
	Error string
}

// DateRO formats a date as "02.01.2006".
func DateRO(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("02.01.2006")
}

// DateInput formats a date for an <input type="date">.
func DateInput(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// DateTimeRO formats a timestamp with date and time.
func DateTimeRO(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("02.01.2006 · 15:04")
}

// TrackStep is one node in the order status timeline.
type TrackStep struct {
	Label string
	State string // "done", "current" or ""
}

// OrderTrackSteps returns the lifecycle nodes with their visual state.
func OrderTrackSteps(o *models.Order) []TrackStep {
	if o == nil {
		return nil
	}
	if o.Status == models.OrderStatusCancelled {
		return []TrackStep{{Label: "Comandă anulată", State: "current"}}
	}
	flow := []models.OrderStatus{
		models.OrderStatusPending,
		models.OrderStatusConfirmed,
		models.OrderStatusPreparing,
		models.OrderStatusShipped,
		models.OrderStatusDelivered,
	}
	cur := -1
	for i, s := range flow {
		if s == o.Status {
			cur = i
		}
	}
	steps := make([]TrackStep, 0, len(flow))
	for i, s := range flow {
		state := ""
		switch {
		case i < cur:
			state = "done"
		case i == cur:
			state = "current"
		}
		steps = append(steps, TrackStep{Label: models.OrderStatusLabel(s), State: state})
	}
	return steps
}

// ActiveClass returns the CSS class for an active admin nav link.
func ActiveClass(cond bool) string {
	if cond {
		return "is-active"
	}
	return ""
}

// PriceInput renders a bani amount as a decimal string for forms.
func PriceInput(bani int64) string {
	return strings.Replace(strconv.FormatFloat(float64(bani)/100, 'f', 2, 64), ".", ",", 1)
}

// BoolRO renders a boolean as "da"/"nu".
func BoolRO(v bool) string {
	if v {
		return "da"
	}
	return "nu"
}

// CategoryName resolves a category slug to its display name.
func CategoryName(list []models.Category, slug string) string {
	for _, c := range list {
		if c.Slug == slug {
			return c.Name
		}
	}
	return ""
}

// ClassIf returns the class name when cond is true.
func ClassIf(cond bool, class string) string {
	if cond {
		return class
	}
	return ""
}
