package repository

import (
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
)

func TestTransitionRules(t *testing.T) {
	cases := []struct {
		current  string
		decision string
		want     string
		allowed  bool
	}{
		{domain.StatusPendingReview, domain.DecisionApprove, domain.StatusApproved, true},
		{domain.StatusPendingReview, domain.DecisionReject, domain.StatusRejected, true},
		{domain.StatusApproved, domain.DecisionSuspend, domain.StatusSuspended, true},
		{domain.StatusSuspended, domain.DecisionReactivate, domain.StatusApproved, true},
		{domain.StatusRejected, domain.DecisionApprove, "", false},
		{domain.StatusPendingReview, domain.DecisionSuspend, "", false},
		{domain.StatusApproved, domain.DecisionApprove, "", false},
		{domain.StatusSuspended, domain.DecisionReject, "", false},
		{domain.StatusApproved, "unknown", "", false},
	}
	for _, tc := range cases {
		got, ok := transition(tc.current, tc.decision)
		if got != tc.want || ok != tc.allowed {
			t.Errorf("transition(%q,%q) = (%q,%v), want (%q,%v)", tc.current, tc.decision, got, ok, tc.want, tc.allowed)
		}
	}
}

func TestItoa(t *testing.T) {
	if got := itoa(0); got != "0" {
		t.Fatalf("itoa(0)=%q", got)
	}
	if got := itoa(101); got != "101" {
		t.Fatalf("itoa(101)=%q", got)
	}
}
