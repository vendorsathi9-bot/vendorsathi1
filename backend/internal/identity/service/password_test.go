package service

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("strong-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "strong-password" {
		t.Fatal("hash should not equal password")
	}
	ok, err := VerifyPassword("strong-password", hash)
	if err != nil || !ok {
		t.Fatalf("verify: ok=%v err=%v hash=%s", ok, err, hash)
	}
	ok, err = VerifyPassword("wrong-password", hash)
	if err != nil || ok {
		t.Fatalf("verify wrong: ok=%v err=%v", ok, err)
	}
}
