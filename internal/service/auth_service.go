package service

import (
	"context"
	"errors"
	"strings"

	"ovk-test/internal/model"
)

type UserStore interface {
	Create(ctx context.Context, email, passwordHash string) (model.User, error)
	ByEmail(ctx context.Context, email string) (model.User, error)
}

type AuthService struct {
	users  UserStore
	tokens *TokenManager
}

func NewAuthService(users UserStore, tokens *TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (model.User, error) {
	email, password, ok := normalizeCredentials(email, password)
	if !ok {
		return model.User{}, model.ErrInvalidInput
	}
	hash, err := HashPassword(password)
	if err != nil {
		return model.User{}, err
	}
	return s.users.Create(ctx, email, hash)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email, password, ok := normalizeCredentials(email, password)
	if !ok {
		return "", model.ErrInvalidInput
	}
	user, err := s.users.ByEmail(ctx, email)
	if errors.Is(err, model.ErrUserNotFound) {
		return "", model.ErrUserNotFound
	}
	if err != nil {
		return "", err
	}
	if !CheckPassword(user.PasswordHash, password) {
		return "", model.ErrUserNotFound
	}
	return s.tokens.Issue(user.ID)
}

func normalizeCredentials(email, password string) (string, string, bool) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(password) < 6 {
		return "", "", false
	}
	return email, password, true
}
