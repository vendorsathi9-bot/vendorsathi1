package domain

import "testing"

func TestCanAcceptNewOrders(t *testing.T) {
	cases := []struct {
		name     string
		approval string
		online   string
		delivery bool
		pickup   bool
		want     bool
	}{
		{"approved online delivery", StatusApproved, Online, true, false, true},
		{"approved online pickup", StatusApproved, Online, false, true, true},
		{"approved online both", StatusApproved, Online, true, true, true},
		{"approved online neither", StatusApproved, Online, false, false, false},
		{"approved offline", StatusApproved, Offline, true, true, false},
		{"pending", StatusPendingReview, Online, true, true, false},
		{"rejected", StatusRejected, Online, true, true, false},
		{"suspended", StatusSuspended, Online, true, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanAcceptNewOrders(tc.approval, tc.online, tc.delivery, tc.pickup); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
