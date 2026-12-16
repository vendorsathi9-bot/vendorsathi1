package reports

import (
	"testing"
	"time"
)

func TestWindowIndiaBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 1, 18, 45, 0, 0, time.UTC) // December 2 in India.
	cases := []struct{ period, from, to string }{
		{"daily", "2026-12-02", "2026-12-03"},
		{"weekly", "2026-11-30", "2026-12-07"},
		{"monthly", "2026-12-01", "2027-01-01"},
	}
	for _, tc := range cases {
		from, to, ok := Window(now, tc.period)
		if !ok || from.Format("2006-01-02") != tc.from || to.Format("2006-01-02") != tc.to {
			t.Fatalf("%s: %v %v %v", tc.period, from, to, ok)
		}
	}
	if _, _, ok := Window(now, "annual"); ok {
		t.Fatal("unsupported period accepted")
	}
}
