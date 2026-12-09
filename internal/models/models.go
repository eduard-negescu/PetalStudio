package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Role identifies what a user is allowed to do.
type Role string

const (
	RoleClient Role = "client"
	RoleAdmin  Role = "admin"
)

// User is a customer or a shop administrator.
type User struct {
	ID            uint   `gorm:"primaryKey"`
	Email         string `gorm:"uniqueIndex;size:255;not null"`
	PasswordHash  string `gorm:"size:255"`
	FullName      string `gorm:"size:255"`
	Phone         string `gorm:"size:40"`
	Role          Role   `gorm:"type:varchar(20);not null;default:client"`
	OAuthProvider string `gorm:"column:oauth_provider;size:40"`
	OAuthID       string `gorm:"column:oauth_id;size:255;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsAdmin reports whether the user has the administrator role.
func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }

// Category groups products by occasion.
type Category struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:120;not null"`
	Slug        string `gorm:"uniqueIndex;size:140;not null"`
	Description string `gorm:"type:text"`
	Products    []Product

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Product is a bouquet offered for sale. Prices are stored in bani (RON cents).
type Product struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:160;not null"`
	Slug        string `gorm:"uniqueIndex;size:180;not null"`
	Description string `gorm:"type:text"`
	PriceBani   int64  `gorm:"not null"`
	Stock       int    `gorm:"not null;default:0"`
	CategoryID  uint   `gorm:"index"`
	Category    Category
	ImageURL    string `gorm:"size:500"`
	IsActive    bool   `gorm:"not null;default:true"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// InStock reports whether at least one unit can be added to a cart.
func (p *Product) InStock() bool { return p.Stock > 0 }

// PriceRON formats the product price as a Romanian leu amount.
func (p *Product) PriceRON() string { return FormatRON(p.PriceBani) }

// Cart belongs either to an anonymous visitor (SessionKey) or to a user.
type Cart struct {
	ID         uint   `gorm:"primaryKey"`
	SessionKey string `gorm:"uniqueIndex;size:64"`
	UserID     *uint  `gorm:"index"`
	User       *User
	Items      []CartItem

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Count returns the total number of units in the cart.
func (c *Cart) Count() int {
	if c == nil {
		return 0
	}
	n := 0
	for i := range c.Items {
		n += c.Items[i].Quantity
	}
	return n
}

// SubtotalBani returns the cart total in bani.
func (c *Cart) SubtotalBani() int64 {
	if c == nil {
		return 0
	}
	var total int64
	for i := range c.Items {
		total += c.Items[i].SubtotalBani()
	}
	return total
}

// IsEmpty reports whether the cart has no items.
func (c *Cart) IsEmpty() bool { return c == nil || len(c.Items) == 0 }

// CartItem is a product with a quantity inside a cart.
type CartItem struct {
	ID        uint `gorm:"primaryKey"`
	CartID    uint `gorm:"index:idx_cart_product,unique"`
	ProductID uint `gorm:"index:idx_cart_product,unique"`
	Product   Product
	Quantity  int    `gorm:"not null;default:1"`
	Label     string `gorm:"size:80"` // optional kraft tag text, per bouquet

	CreatedAt time.Time
	UpdatedAt time.Time
}

// SubtotalBani returns the line total in bani.
func (ci *CartItem) SubtotalBani() int64 {
	return ci.Product.PriceBani * int64(ci.Quantity)
}

// OrderStatus is the lifecycle state of an order.
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "in_asteptare"
	OrderStatusConfirmed OrderStatus = "confirmata"
	OrderStatusPreparing OrderStatus = "in_pregatire"
	OrderStatusShipped   OrderStatus = "expediata"
	OrderStatusDelivered OrderStatus = "livrata"
	OrderStatusCancelled OrderStatus = "anulata"
)

// PaymentStatus tracks whether Stripe confirmed the payment.
type PaymentStatus string

const (
	PaymentUnpaid PaymentStatus = "neplatit"
	PaymentPaid   PaymentStatus = "platit"
)

// OrderStatuses lists valid status values in display order.
var OrderStatuses = []OrderStatus{
	OrderStatusPending,
	OrderStatusConfirmed,
	OrderStatusPreparing,
	OrderStatusShipped,
	OrderStatusDelivered,
	OrderStatusCancelled,
}

// OrderStatusLabel returns the Romanian label for a status.
func OrderStatusLabel(s OrderStatus) string {
	switch s {
	case OrderStatusPending:
		return "În așteptare"
	case OrderStatusConfirmed:
		return "Confirmată"
	case OrderStatusPreparing:
		return "În pregătire"
	case OrderStatusShipped:
		return "Expediată"
	case OrderStatusDelivered:
		return "Livrată"
	case OrderStatusCancelled:
		return "Anulată"
	default:
		return string(s)
	}
}

// PaymentStatusLabel returns the Romanian label for a payment status.
func PaymentStatusLabel(s PaymentStatus) string {
	if s == PaymentPaid {
		return "Plătit"
	}
	return "Neplătit"
}

// CanTransitionTo reports whether a status change is allowed. Cancelling is
// possible until the order ships; otherwise the flow advances one step.
func (o *Order) CanTransitionTo(next OrderStatus) bool {
	if o == nil {
		return false
	}
	cur := o.Status
	if cur == next {
		return false
	}
	if cur == OrderStatusDelivered || cur == OrderStatusCancelled {
		return false
	}
	if next == OrderStatusCancelled {
		return cur != OrderStatusShipped
	}
	order := []OrderStatus{
		OrderStatusPending,
		OrderStatusConfirmed,
		OrderStatusPreparing,
		OrderStatusShipped,
		OrderStatusDelivered,
	}
	rank := func(s OrderStatus) int {
		for i, v := range order {
			if v == s {
				return i
			}
		}
		return -1
	}
	return rank(next) == rank(cur)+1
}

// Order is a placed purchase with delivery details.
type Order struct {
	ID              uint   `gorm:"primaryKey"`
	OrderNumber     string `gorm:"uniqueIndex;size:32;not null"`
	UserID          uint   `gorm:"index;not null"`
	User            User
	Status          OrderStatus   `gorm:"type:varchar(24);not null;default:in_asteptare"`
	PaymentStatus   PaymentStatus `gorm:"type:varchar(16);not null;default:neplatit"`
	StripeSessionID string        `gorm:"size:255;index"`

	RecipientName   string    `gorm:"size:160;not null"`
	RecipientPhone  string    `gorm:"size:40;not null"`
	DeliveryAddress string    `gorm:"size:255;not null"`
	DeliveryCity    string    `gorm:"size:120;not null"`
	DeliveryDate    time.Time `gorm:"not null"`
	CardMessage     string    `gorm:"type:text"`
	Notes           string    `gorm:"type:text"`

	TotalBani int64 `gorm:"not null"`
	Items     []OrderItem

	CreatedAt time.Time
	UpdatedAt time.Time
}

// TotalRON formats the order total as a Romanian leu amount.
func (o *Order) TotalRON() string { return FormatRON(o.TotalBani) }

// OrderItem is a snapshot of a product at the moment of purchase.
type OrderItem struct {
	ID                  uint `gorm:"primaryKey"`
	OrderID             uint `gorm:"index;not null"`
	ProductID           uint `gorm:"index"`
	Product             *Product
	Quantity            int    `gorm:"not null"`
	UnitPriceBani       int64  `gorm:"not null"`
	ProductNameSnapshot string `gorm:"size:160;not null"`
	ProductSlugSnapshot string `gorm:"size:180"`
	LabelSnapshot       string `gorm:"size:80"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// SubtotalBani returns the line total in bani.
func (oi *OrderItem) SubtotalBani() int64 {
	return oi.UnitPriceBani * int64(oi.Quantity)
}

// Notification is an in-app message. UserID nil targets all admins.
type Notification struct {
	ID        uint  `gorm:"primaryKey"`
	UserID    *uint `gorm:"index"`
	User      *User
	Type      string `gorm:"size:60;not null"`
	Message   string `gorm:"type:text;not null"`
	IsRead    bool   `gorm:"not null;default:false"`
	CreatedAt time.Time
}

// FormatRON renders an integer amount of bani as "1.234,56 lei".
func FormatRON(bani int64) string {
	neg := bani < 0
	if neg {
		bani = -bani
	}
	whole := bani / 100
	cents := bani % 100
	s := fmt.Sprintf("%d", whole)
	// group thousands with dots
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, c)
	}
	res := fmt.Sprintf("%s,%02d lei", string(out), cents)
	if neg {
		res = "-" + res
	}
	return res
}

// AutoMigrate creates or updates all tables.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&Category{},
		&Product{},
		&Cart{},
		&CartItem{},
		&Order{},
		&OrderItem{},
		&Notification{},
	)
}
