package service

import "testing"

func TestCalculateCommission(t *testing.T) {
	cases := []struct {
		name            string
		subtotal, total int64
		basis           string
		points          int
		want            int64
	}{
		{"subtotal", 10000, 11500, "order_subtotal", 500, 500},
		{"total includes delivery", 10000, 11500, "total_order_amount", 500, 575},
		{"round half up", 101, 101, "order_subtotal", 500, 5},
		{"zero rate", 10000, 11500, "total_order_amount", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := calculateCommission(tc.subtotal, tc.total, tc.basis, tc.points)
			if got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}
