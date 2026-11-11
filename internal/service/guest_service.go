package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"ovk-test/internal/model"
)

type GuestStore interface {
	List(ctx context.Context, userID int64, q string) ([]model.Guest, error)
	ByID(ctx context.Context, userID, id int64) (model.Guest, error)
	Create(ctx context.Context, userID int64, in model.GuestInput) (model.Guest, error)
	Update(ctx context.Context, userID, id int64, in model.GuestInput) (model.Guest, error)
	Delete(ctx context.Context, userID, id int64) error
}

type GuestService struct {
	guests GuestStore
}

func NewGuestService(guests GuestStore) *GuestService {
	return &GuestService{guests: guests}
}

func (s *GuestService) List(ctx context.Context, userID int64, q string) ([]model.Guest, error) {
	return s.guests.List(ctx, userID, q)
}

func (s *GuestService) Get(ctx context.Context, userID, id int64) (model.Guest, error) {
	return s.guests.ByID(ctx, userID, id)
}

func (s *GuestService) Create(ctx context.Context, userID int64, in model.GuestInput) (model.Guest, error) {
	normalized, err := normalizeGuestInput(in)
	if err != nil {
		return model.Guest{}, err
	}
	return s.guests.Create(ctx, userID, normalized)
}

func (s *GuestService) Update(ctx context.Context, userID, id int64, in model.GuestInput) (model.Guest, error) {
	normalized, err := normalizeGuestInput(in)
	if err != nil {
		return model.Guest{}, err
	}
	return s.guests.Update(ctx, userID, id, normalized)
}

func (s *GuestService) Delete(ctx context.Context, userID, id int64) error {
	return s.guests.Delete(ctx, userID, id)
}

func normalizeGuestInput(in model.GuestInput) (model.GuestInput, error) {
	in.FullName = strings.TrimSpace(in.FullName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.RoomNumber = strings.TrimSpace(in.RoomNumber)
	in.CheckIn = strings.TrimSpace(in.CheckIn)
	in.CheckOut = strings.TrimSpace(in.CheckOut)

	if in.FullName == "" || in.Phone == "" || in.RoomNumber == "" || in.CheckIn == "" || in.CheckOut == "" {
		return model.GuestInput{}, errors.New("full_name, phone, room_number, check_in, check_out required")
	}
	checkIn, err := time.Parse("2006-01-02", in.CheckIn)
	if err != nil {
		return model.GuestInput{}, errors.New("check_in must be YYYY-MM-DD")
	}
	checkOut, err := time.Parse("2006-01-02", in.CheckOut)
	if err != nil {
		return model.GuestInput{}, errors.New("check_out must be YYYY-MM-DD")
	}
	if checkOut.Before(checkIn) {
		return model.GuestInput{}, errors.New("check_out must be >= check_in")
	}
	return in, nil
}
