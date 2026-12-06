package models

import "testing"

func TestFormatRON(t *testing.T) {
	cases := []struct {
		bani int64
		want string
	}{
		{0, "0,00 lei"},
		{5, "0,05 lei"},
		{105, "1,05 lei"},
		{18900, "189,00 lei"},
		{123456, "1.234,56 lei"},
		{100000000, "1.000.000,00 lei"},
		{-18900, "-189,00 lei"},
	}
	for _, c := range cases {
		if got := FormatRON(c.bani); got != c.want {
			t.Errorf("FormatRON(%d) = %q, want %q", c.bani, got, c.want)
		}
	}
}

func TestCanTransitionTo(t *testing.T) {
	cases := []struct {
		from OrderStatus
		to   OrderStatus
		want bool
	}{
		{OrderStatusPending, OrderStatusConfirmed, true},
		{OrderStatusPending, OrderStatusPreparing, false},
		{OrderStatusConfirmed, OrderStatusPreparing, true},
		{OrderStatusPreparing, OrderStatusShipped, true},
		{OrderStatusShipped, OrderStatusDelivered, true},
		{OrderStatusDelivered, OrderStatusCancelled, false},
		{OrderStatusCancelled, OrderStatusConfirmed, false},
		{OrderStatusPending, OrderStatusCancelled, true},
		{OrderStatusShipped, OrderStatusCancelled, false},
		{OrderStatusPending, OrderStatusPending, false},
	}
	for _, c := range cases {
		o := &Order{Status: c.from}
		if got := o.CanTransitionTo(c.to); got != c.want {
			t.Errorf("%s -> %s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestCartTotals(t *testing.T) {
	cart := &Cart{Items: []CartItem{
		{Quantity: 2, Product: Product{PriceBani: 18900}},
		{Quantity: 1, Product: Product{PriceBani: 14900}},
	}}
	if got := cart.Count(); got != 3 {
		t.Errorf("Count() = %d, want 3", got)
	}
	if got := cart.SubtotalBani(); got != 52700 {
		t.Errorf("SubtotalBani() = %d, want 52700", got)
	}
	if (*Cart)(nil).IsEmpty() != true {
		t.Error("nil cart should be empty")
	}
	if cart.IsEmpty() {
		t.Error("non-empty cart reported empty")
	}
}
