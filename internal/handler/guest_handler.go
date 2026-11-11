package handler

import (
	"errors"
	"net/http"
	"strconv"

	"ovk-test/internal/httputil"
	"ovk-test/internal/middleware"
	"ovk-test/internal/model"
	"ovk-test/internal/service"
)

type GuestHandler struct {
	guests *service.GuestService
}

func NewGuestHandler(guests *service.GuestService) *GuestHandler {
	return &GuestHandler{guests: guests}
}

func (h *GuestHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.guests.List(r.Context(), userID, r.URL.Query().Get("q"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not list guests")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *GuestHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var in model.GuestInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	g, err := h.guests.Create(r.Context(), userID, in)
	if err != nil && isValidationError(err) {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create guest")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, g)
}

func (h *GuestHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	g, err := h.guests.Get(r.Context(), userID, id)
	if errors.Is(err, model.ErrGuestNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not get guest")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, g)
}

func (h *GuestHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	var in model.GuestInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	g, err := h.guests.Update(r.Context(), userID, id, in)
	if err != nil && isValidationError(err) {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, model.ErrGuestNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update guest")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, g)
}

func (h *GuestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	err := h.guests.Delete(r.Context(), userID, id)
	if errors.Is(err, model.ErrGuestNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete guest")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userAndID(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return 0, 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return 0, 0, false
	}
	return userID, id, true
}

func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return msg == "full_name, phone, room_number, check_in, check_out required" ||
		msg == "check_in must be YYYY-MM-DD" ||
		msg == "check_out must be YYYY-MM-DD" ||
		msg == "check_out must be >= check_in"
}
