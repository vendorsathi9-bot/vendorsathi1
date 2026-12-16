package domain

import "testing"

func TestValidOrderTransition(t *testing.T) {
	cases := []struct {
		from, to OrderStatus
		want     bool
	}{
		{OrderStatusPlaced, OrderStatusAccepted, true},
		{OrderStatusPlaced, OrderStatusRejected, true},
		{OrderStatusPlaced, OrderStatusTimedOut, true},
		{OrderStatusPlaced, OrderStatusDelivered, false},
		{OrderStatusAccepted, OrderStatusPreparing, true},
		{OrderStatusAccepted, OrderStatusRejected, true},
		{OrderStatusPreparing, OrderStatusReady, true},
		{OrderStatusReady, OrderStatusOutForDelivery, true},
		{OrderStatusReady, OrderStatusDelivered, true}, // pickup handover
		{OrderStatusOutForDelivery, OrderStatusDelivered, true},
		{OrderStatusOutForDelivery, OrderStatusFailed, true},
		{OrderStatusDelivered, OrderStatusCancelled, false},
		{OrderStatusCancelled, OrderStatusAccepted, false},
		{OrderStatusTimedOut, OrderStatusAccepted, false},
		{OrderStatusRejected, OrderStatusPreparing, false},
	}
	for _, tc := range cases {
		if got := ValidOrderTransition(tc.from, tc.to); got != tc.want {
			t.Errorf("ValidOrderTransition(%s,%s)=%v want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestValidPaymentTransition(t *testing.T) {
	cases := []struct {
		from, to PaymentStatus
		want     bool
	}{
		{PaymentStatusPending, PaymentStatusPaid, true},
		{PaymentStatusPending, PaymentStatusFailed, true},
		{PaymentStatusPending, PaymentStatusExpired, true},
		{PaymentStatusPaid, PaymentStatusRefunded, true},
		{PaymentStatusFailed, PaymentStatusPaid, false},
		{PaymentStatusExpired, PaymentStatusPaid, false},
		{PaymentStatusRefunded, PaymentStatusPaid, false},
	}
	for _, tc := range cases {
		if got := ValidPaymentTransition(tc.from, tc.to); got != tc.want {
			t.Errorf("ValidPaymentTransition(%s,%s)=%v want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestMoneyJSONRoundTrip(t *testing.T) {
	tests := []struct {
		paise int64
		want  string
	}{
		{0, `"0.00"`},
		{1, `"0.01"`},
		{100, `"1.00"`},
		{12345, `"123.45"`},
	}
	for _, tc := range tests {
		got, err := NewMoney(tc.paise).MarshalJSON()
		if err != nil || string(got) != tc.want {
			t.Fatalf("marshal %d = %s, %v; want %s", tc.paise, got, err, tc.want)
		}
		var back Money
		if err := back.UnmarshalJSON(got); err != nil {
			t.Fatalf("unmarshal %s: %v", got, err)
		}
		if back.Paise != tc.paise {
			t.Fatalf("round trip %d -> %d", tc.paise, back.Paise)
		}
	}
	for _, bad := range []string{`"-1"`, `"1.234"`, `"abc"`, `""`} {
		var m Money
		if err := m.UnmarshalJSON([]byte(bad)); err == nil {
			t.Fatalf("expected error for %s", bad)
		}
	}
}
