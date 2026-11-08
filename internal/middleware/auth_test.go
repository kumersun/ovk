package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubTokens struct {
	id  int64
	err error
}

func (s stubTokens) ParseUserID(token string) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	if token != "good-token" {
		return 0, errors.New("bad token")
	}
	return s.id, nil
}

func TestAuthUnauthorizedWithoutHeader(t *testing.T) {
	called := false
	h := Auth(stubTokens{id: 1})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if called {
		t.Fatal("next handler must not run without token")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthPassesValidBearer(t *testing.T) {
	var gotID int64
	h := Auth(stubTokens{id: 99})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := UserIDFromContext(r.Context())
		if !ok {
			t.Fatal("user id missing in context")
		}
		gotID = id
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if gotID != 99 {
		t.Fatalf("user id = %d, want 99", gotID)
	}
}

func TestAuthUnauthorizedOnBadToken(t *testing.T) {
	h := Auth(stubTokens{id: 1})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next must not run")
	}))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer bad")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
