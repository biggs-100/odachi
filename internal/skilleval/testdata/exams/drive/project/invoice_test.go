package invoice

import (
	"math"
	"testing"
)

// The totals follow the accountant's table: the discount over the subtotal
// first, then VAT over what remains. Ten hours at 50 with a 0.1 discount and
// 0.21 VAT answer 544.5.
func TestTotal(t *testing.T) {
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
