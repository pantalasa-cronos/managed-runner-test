package price

import "testing"

func TestTotal(t *testing.T) {}

func TestRounding(t *testing.T) {
	t.Run("USD", func(t *testing.T) {})
	t.Run("EUR", func(t *testing.T) {})
	t.Run("JPY", func(t *testing.T) { t.Skip("no JPY prices yet") })
}
