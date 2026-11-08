package guest

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ovk-test/internal/httpx"
	"ovk-test/internal/middleware"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.repo.List(r.Context(), userID, r.URL.Query().Get("q"))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not list guests")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	in, err := decodeUpsert(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	g, err := h.repo.Create(r.Context(), userID, in)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not create guest")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	g, err := h.repo.ByID(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not get guest")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, g)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	in, err := decodeUpsert(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	g, err := h.repo.Update(r.Context(), userID, id, in)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not update guest")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, g)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := userAndID(w, r)
	if !ok {
		return
	}
	err := h.repo.Delete(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "guest not found")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "could not delete guest")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userAndID(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return 0, 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		return 0, 0, false
	}
	return userID, id, true
}

func decodeUpsert(r *http.Request) (UpsertRequest, error) {
	var in UpsertRequest
	if err := httpx.DecodeJSON(r, &in); err != nil {
		return UpsertRequest{}, errors.New("invalid json body")
	}
	in.FullName = strings.TrimSpace(in.FullName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.RoomNumber = strings.TrimSpace(in.RoomNumber)
	in.CheckIn = strings.TrimSpace(in.CheckIn)
	in.CheckOut = strings.TrimSpace(in.CheckOut)
	if in.Note == "" {
		in.Note = ""
	}

	if in.FullName == "" || in.Phone == "" || in.RoomNumber == "" || in.CheckIn == "" || in.CheckOut == "" {
		return UpsertRequest{}, errors.New("full_name, phone, room_number, check_in, check_out required")
	}
	checkIn, err := time.Parse("2006-01-02", in.CheckIn)
	if err != nil {
		return UpsertRequest{}, errors.New("check_in must be YYYY-MM-DD")
	}
	checkOut, err := time.Parse("2006-01-02", in.CheckOut)
	if err != nil {
		return UpsertRequest{}, errors.New("check_out must be YYYY-MM-DD")
	}
	if checkOut.Before(checkIn) {
		return UpsertRequest{}, errors.New("check_out must be >= check_in")
	}
	return in, nil
}
