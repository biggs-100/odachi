package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadRates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rates.csv")
	if err := os.WriteFile(path, []byte("currency,rate\nUSD,0.92\n"), 0o644); err != nil {
		t.Fatalf("write the table: %v", err)
	}
	rates, err := readRates(path)
	if err != nil {
		t.Fatalf("readRates: %v", err)
	}
	if rates["USD"] != 0.92 {
		t.Errorf("USD = %v, want 0.92", rates["USD"])
	}
}
