package service

import (
	"strings"
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	const password = "secret1"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == password {
		t.Fatal("hash must not equal plaintext password")
	}
	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") {
		t.Fatalf("expected bcrypt hash prefix, got %q", hash)
	}
	if !CheckPassword(hash, password) {
		t.Fatal("CheckPassword should accept correct password")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Fatal("CheckPassword should reject wrong password")
	}
}
