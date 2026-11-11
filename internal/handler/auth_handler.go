package handler

import (
	"errors"
	"net/http"

	"ovk-test/internal/httputil"
	"ovk-test/internal/middleware"
	"ovk-test/internal/model"
	"ovk-test/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	user, err := h.auth.Register(r.Context(), req.Email, req.Password)
	if errors.Is(err, model.ErrInvalidInput) {
		httputil.WriteError(w, http.StatusBadRequest, "email and password (min 6 chars) required")
		return
	}
	if errors.Is(err, model.ErrEmailTaken) {
		httputil.WriteError(w, http.StatusConflict, "email already taken")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":    user.ID,
		"email": user.Email,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	token, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if errors.Is(err, model.ErrInvalidInput) {
		httputil.WriteError(w, http.StatusBadRequest, "email and password (min 6 chars) required")
		return
	}
	if errors.Is(err, model.ErrUserNotFound) {
		httputil.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not login")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"user_id": userID})
}
