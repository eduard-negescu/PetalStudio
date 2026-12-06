package payments

import (
	"fmt"
	"strconv"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/webhook"

	"petalstudio/internal/config"
	"petalstudio/internal/models"
)

// Client is a thin wrapper around the Stripe Go SDK.
type Client struct {
	secretKey     string
	webhookSecret string
	currency      string
	enabled       bool
}

// New builds a Stripe client. When no secret key is configured the client is
// disabled and Checkout creation returns ErrDisabled so the app still boots.
func New(cfg config.Config) *Client {
	if cfg.StripeSecretKey != "" {
		stripe.Key = cfg.StripeSecretKey
	}
	return &Client{
		secretKey:     cfg.StripeSecretKey,
		webhookSecret: cfg.StripeWebhookSecret,
		currency:      cfg.StripeCurrency,
		enabled:       cfg.StripeSecretKey != "",
	}
}

// Enabled reports whether a Stripe secret key is configured.
func (c *Client) Enabled() bool { return c.enabled }

// ErrDisabled is returned when checkout is requested without Stripe creds.
var ErrDisabled = fmt.Errorf("stripe nu este configurat")

// CreateCheckout creates a Stripe Checkout Session for the order and returns
// its hosted URL.
func (c *Client) CreateCheckout(order *models.Order, successURL, cancelURL string) (string, error) {
	if !c.enabled {
		return "", ErrDisabled
	}

	lineItems := make([]*stripe.CheckoutSessionLineItemParams, 0, len(order.Items))
	for i := range order.Items {
		it := &order.Items[i]
		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			Quantity: stripe.Int64(int64(it.Quantity)),
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String(c.currency),
				UnitAmount: stripe.Int64(it.UnitPriceBani),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(it.ProductNameSnapshot),
				},
			},
		})
	}

	params := &stripe.CheckoutSessionParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems:         lineItems,
		SuccessURL:        stripe.String(successURL),
		CancelURL:         stripe.String(cancelURL),
		ClientReferenceID: stripe.String(order.OrderNumber),
		CustomerEmail:     stripe.String(order.User.Email),
		Metadata: map[string]string{
			"order_id":     strconv.FormatUint(uint64(order.ID), 10),
			"order_number": order.OrderNumber,
		},
	}

	s, err := session.New(params)
	if err != nil {
		return "", fmt.Errorf("stripe checkout session: %w", err)
	}
	return s.URL, nil
}

// ParseWebhook verifies the Stripe signature and returns the event.
func (c *Client) ParseWebhook(payload []byte, signature string) (stripe.Event, error) {
	if c.webhookSecret == "" {
		return stripe.Event{}, fmt.Errorf("STRIPE_WEBHOOK_SECRET nu este configurat")
	}
	return webhook.ConstructEvent(payload, signature, c.webhookSecret)
}

// Currency returns the configured ISO currency code.
func (c *Client) Currency() string { return c.currency }
