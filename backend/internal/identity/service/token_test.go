package service

import (
	"testing"
	"time"
)

func TestTokenManagerCreateParse(t *testing.T) {
	tm := NewTokenManager("12345678901234567890123456789012", 15*time.Minute)
	tok, expSec, err := tm.IssueAccessToken("usr1", []string{"customer"}, time.Now().UTC())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if tok == "" || expSec <= 0 {
		t.Fatalf("bad token/exp: %q %d", tok, expSec)
	}
	claims, err := tm.ParseAccessToken(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "usr1" || len(claims.Roles) != 1 || claims.Roles[0] != "customer" {
		t.Fatalf("claims: %+v", claims)
	}
}

func TestTokenManagerRejectsInvalid(t *testing.T) {
	tm := NewTokenManager("12345678901234567890123456789012", 15*time.Minute)
	if _, err := tm.ParseAccessToken("not-a-token"); err == nil {
		t.Fatal("expected error")
	}
	other := NewTokenManager("abcdefghijklmnopqrstuvwxyz123456", 15*time.Minute)
	tok, _, _ := other.IssueAccessToken("usr1", []string{"customer"}, time.Now().UTC())
	if _, err := tm.ParseAccessToken(tok); err == nil {
		t.Fatal("expected signature error")
	}
}
