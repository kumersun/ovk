package auth

import (
	"errors"
	"net/http"
	"strings"

	"ovk-test/internal/httpx"
	"ovk-test/internal/middleware"
)

type Handler struct {
	repo   *Repo
	tokens *TokenManager
}

func NewHandler(repo *Repo, tokens *TokenManager) *Handler {
	return &Handler{repo: repo, tokens: tokens}
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	email, password, ok := normalizeCredentials(req.Email, req.Password)
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "email and password (min 6 chars) required")
		return
	}

	hash, err := HashPassword(password)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	user, err := h.repo.Create(r.Context(), email, hash)
	if errors.Is(err, ErrEmailTaken) {
		httpx.WriteError(w, http.StatusConflict, "email already taken")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":    user.ID,
		"email": user.Email,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	email, password, ok := normalizeCredentials(req.Email, req.Password)
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "email and password (min 6 chars) required")
		return
	}

	user, err := h.repo.ByEmail(r.Context(), email)
	if errors.Is(err, ErrUserNotFound) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not login")
		return
	}
	if !CheckPassword(user.PasswordHash, password) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := h.tokens.Issue(user.ID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user_id": userID})
}

func normalizeCredentials(email, password string) (string, string, bool) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) < 6 {
		return "", "", false
	}
	return email, password, true
}
