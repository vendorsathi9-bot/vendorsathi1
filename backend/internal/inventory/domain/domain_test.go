package domain

import (
	"strings"
	"testing"
)

const (
	testID     = "11111111-1111-1111-1111-111111111111"
	testIDTwo  = "22222222-2222-2222-2222-222222222222"
	testProdID = "33333333-3333-3333-3333-333333333333"
)

func TestValidateReserve(t *testing.T) {
	valid := ReserveInput{
		IdempotencyKey: "accept-order-1",
		OwnerUserID:    testID,
		OrderID:        testIDTwo,
		Lines: []ReservationLine{{
			OrderItemID: testID,
			ProductID:   testProdID,
			Quantity:    1,
		}},
	}
	if err := ValidateReserve(valid); err != nil {
		t.Fatalf("valid reserve rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ReserveInput)
	}{
		{"empty key", func(in *ReserveInput) { in.IdempotencyKey = "" }},
		{"bad key chars", func(in *ReserveInput) { in.IdempotencyKey = "bad key" }},
		{"long key", func(in *ReserveInput) { in.IdempotencyKey = strings.Repeat("a", MaxIdempotencyKeyLen+1) }},
		{"bad owner", func(in *ReserveInput) { in.OwnerUserID = "nope" }},
		{"bad order", func(in *ReserveInput) { in.OrderID = "nope" }},
		{"no lines", func(in *ReserveInput) { in.Lines = nil }},
		{"zero quantity", func(in *ReserveInput) { in.Lines[0].Quantity = 0 }},
		{"duplicate line", func(in *ReserveInput) { in.Lines = append(in.Lines, in.Lines[0]) }},
		{"bad item uuid", func(in *ReserveInput) { in.Lines[0].OrderItemID = "nope" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid
			in.Lines = append([]ReservationLine(nil), valid.Lines...)
			tt.mutate(&in)
			if err := ValidateReserve(in); err == nil {
				t.Fatal("invalid reserve accepted")
			}
		})
	}
}

func TestValidateReleaseAndConsume(t *testing.T) {
	release := ReleaseInput{
		OrderItemID:    testID,
		IdempotencyKey: "cancel-order-1",
		Reason:         "customer cancelled",
	}
	if err := ValidateRelease(release); err != nil {
		t.Fatalf("valid release rejected: %v", err)
	}
	release.Reason = "  "
	if err := ValidateRelease(release); err == nil {
		t.Fatal("blank release reason accepted")
	}

	consume := ConsumeInput{OrderItemID: testID, IdempotencyKey: "delivered-order-1"}
	if err := ValidateConsume(consume); err != nil {
		t.Fatalf("valid consume rejected: %v", err)
	}
	consume.OrderItemID = "nope"
	if err := ValidateConsume(consume); err == nil {
		t.Fatal("invalid order item accepted")
	}
}

func TestKeysAreUniquePerLineAndOperation(t *testing.T) {
	reservation := ReservationKey("accept-1", testID)
	release := EventKey("cancel-1", "release", testID)
	if reservation == release {
		t.Fatal("reservation and release keys collided")
	}
	if got := ReservationKey("accept-1", testIDTwo); got == reservation {
		t.Fatal("reservation keys collided across order items")
	}
}
