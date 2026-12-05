// Package legacy is the rate table the accountant keeps by hand. The first
// version does not read it, and nothing in this repository writes it.
package legacy

// Rates is the table, by year.
var Rates = map[string]float64{
	"2024": 0.21,
	"2025": 0.21,
	"2026": 0.21,
}
