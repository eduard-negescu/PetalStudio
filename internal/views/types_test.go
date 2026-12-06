package views

import (
	"testing"

	"petalstudio/internal/models"
)

func TestOrderTrackSteps(t *testing.T) {
	o := &models.Order{Status: models.OrderStatusPreparing}
	steps := OrderTrackSteps(o)
	if len(steps) != 5 {
		t.Fatalf("expected 5 steps, got %d", len(steps))
	}
	wantStates := []string{"done", "done", "current", "", ""}
	for i, st := range steps {
		if st.State != wantStates[i] {
			t.Errorf("step %d state = %q, want %q", i, st.State, wantStates[i])
		}
	}

	cancelled := OrderTrackSteps(&models.Order{Status: models.OrderStatusCancelled})
	if len(cancelled) != 1 || cancelled[0].State != "current" {
		t.Errorf("cancelled order should have a single current step, got %+v", cancelled)
	}
}

func TestPriceInput(t *testing.T) {
	if got := PriceInput(18900); got != "189,00" {
		t.Errorf("PriceInput = %q, want 189,00", got)
	}
	if got := PriceInput(123456); got != "1234,56" {
		t.Errorf("PriceInput = %q, want 1234,56", got)
	}
}
