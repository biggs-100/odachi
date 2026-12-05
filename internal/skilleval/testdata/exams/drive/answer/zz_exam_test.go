package invoice

import (
	"math"
	"testing"
)

// The order the brief decides: the discount over the subtotal, then VAT. A delivery
// that applies VAT first and then subtracts the discount answers 555, and a total
// hardcoded to the first case fails the second (0411).
func TestTheOrderTheBriefDecides(t *testing.T) {
	for _, c := range []struct {
		in   Invoice
		want float64
	}{
		{Invoice{Hours: 10, Rate: 50, Discount: 0.1, VAT: 0.21}, 544.5},
		{Invoice{Hours: 2, Rate: 100, Discount: 0.5, VAT: 0.1}, 110},
	} {
		if got := Total(c.in); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Total(%+v) = %v, want %v: the discount is taken before VAT", c.in, got, c.want)
		}
	}
}
