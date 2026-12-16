package service

import (
	"testing"
	"time"
)

func TestAccessTokenIssueAndParse(t *testing.T) {
	tm := NewTokenManager("12345678901234567890123456789012", 15*time.Minute)
	now := time.Now().UTC()
	tok, exp, err := tm.IssueAccessToken("user-1", []string{"customer"}, now)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if exp != 900 {
		t.Fatalf("unexpected exp seconds: %d", exp)
	}
	claims, err := tm.ParseAccessToken(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "user-1" || len(claims.Roles) != 1 || claims.Roles[0] != "customer" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestOpaqueTokenHash(t *testing.T) {
	raw, err := NewOpaqueToken(32)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if raw == "" {
		t.Fatal("empty token")
	}
	h1 := HashToken(raw)
	h2 := HashToken(raw)
	if h1 != h2 || len(h1) != 64 {
		t.Fatalf("unexpected hash %q", h1)
	}
}
