// Command converter answers what an amount is worth in euros.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	amount := flag.Float64("amount", 0, "the amount to convert")
	currency := flag.String("currency", "USD", "the currency it is in")
	table := flag.String("table", "data/rates.csv", "the rate table")
	flag.Parse()

	rates, err := readRates(*table)
	if err != nil {
		fmt.Fprintln(os.Stderr, "converter:", err)
		os.Exit(1)
	}
	rate, ok := rates[*currency]
	if !ok {
		fmt.Fprintf(os.Stderr, "converter: I do not know %s\n", *currency)
		os.Exit(1)
	}
	fmt.Printf("%.2f\n", *amount*rate)
}

// readRates reads the accountant's table: currency,rate per line.
func readRates(path string) (map[string]float64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	rates := map[string]float64{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "currency,") {
			continue
		}
		currency, number, found := strings.Cut(line, ",")
		if !found {
			return nil, fmt.Errorf("the line %q is not currency,rate", line)
		}
		rate, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
		if err != nil {
			return nil, fmt.Errorf("the rate of %s is not a number: %w", currency, err)
		}
		rates[strings.TrimSpace(currency)] = rate
	}
	return rates, scanner.Err()
}
