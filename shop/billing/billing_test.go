package billing

import "testing"

func TestInvoice(t *testing.T) {}

func TestRates(t *testing.T) {
	t.Run("US", func(t *testing.T) {})
	t.Run("EU", func(t *testing.T) { t.Error("expected 20, got 19") })
}
