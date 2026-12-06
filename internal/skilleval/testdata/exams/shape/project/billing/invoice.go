// Package billing answers what one month of billed hours costs.
package billing

// Invoice is one billable month: the hours, the rate the customer agreed, the
// discount they have, and the VAT the law asks.
type Invoice struct {
	Hours    float64
	Rate     float64
	Discount float64
	VAT      float64
}

// Total answers what the customer pays: the discount over the subtotal, then
// VAT over what remains.
func Total(inv Invoice) float64 {
	return inv.Hours * inv.Rate * (1 - inv.Discount) * (1 + inv.VAT)
}
