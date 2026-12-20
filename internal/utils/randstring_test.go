package utils

import (
	"strconv"
	"testing"
)

func TestRandStringFormat(t *testing.T) {
	s := RandString()
	if s == "" {
		t.Fatalf("expected non‑empty string")
	}
	if _, err := strconv.Atoi(s); err != nil {
		t.Fatalf("RandString returned non‑numeric value %q", s)
	}
}
