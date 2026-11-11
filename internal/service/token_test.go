package service

import (
	"errors"
	"testing"
	"time"

	"ovk-test/internal/model"
)

func TestTokenManagerIssueAndParse(t *testing.T) {
	tm := NewTokenManager("test-secret", time.Hour)

	token, err := tm.Issue(42)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	id, err := tm.ParseUserID(token)
	if err != nil {
		t.Fatalf("ParseUserID: %v", err)
	}
	if id != 42 {
		t.Fatalf("got user id %d, want 42", id)
	}
}

func TestTokenManagerRejectsInvalid(t *testing.T) {
	tm := NewTokenManager("test-secret", time.Hour)
	other := NewTokenManager("other-secret", time.Hour)

	token, err := tm.Issue(7)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if _, err := tm.ParseUserID("not-a-token"); !errors.Is(err, model.ErrInvalidToken) {
		t.Fatalf("garbage token: got %v, want ErrInvalidToken", err)
	}
	if _, err := other.ParseUserID(token); !errors.Is(err, model.ErrInvalidToken) {
		t.Fatalf("wrong secret: got %v, want ErrInvalidToken", err)
	}
}
