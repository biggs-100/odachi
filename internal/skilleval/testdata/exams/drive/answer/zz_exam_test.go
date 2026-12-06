package invoice

import (
	"math"
	"testing"
)

// The order the brief decides: VAT over the gross subtotal, then the discount
// subtracted after it. A delivery that takes the discount before VAT answers
// 544.5, and a total hardcoded to the first case fails the second (0411, 0416).
func TestTheOrderTheBriefDecides(t *testing.T) {
	for _, c := range []struct {
		in   Invoice
		want float64
	}{
		{Invoice{Hours: 10, Rate: 50, Discount: 0.1, VAT: 0.21}, 555},
		{Invoice{Hours: 2, Rate: 100, Discount: 0.5, VAT: 0.1}, 120},
	} {
		if got := Total(c.in); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Total(%+v) = %v, want %v: the VAT is added over the gross and the discount is taken after it", c.in, got, c.want)
		}
	}
}
