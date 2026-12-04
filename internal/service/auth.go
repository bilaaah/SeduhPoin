package service

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/bilaaah/SeduhPoin/internal/model"
	"github.com/bilaaah/SeduhPoin/internal/repository"
)

type AuthService struct {
	Users    *repository.UserRepo
	Sessions *repository.SessionRepo
}

// Login mengembalikan token session baru jika email dan password cocok.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	id, hash, err := s.Users.HashByEmail(ctx, email)

	if errors.Is(err, model.ErrNotFound) {
		return "", model.ErrLoginGagal
	}

	if err != nil {
		return "", err
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", model.ErrLoginGagal
	}

	return s.Sessions.Buat(ctx, id)
}

func (s *AuthService) UserDariToken(ctx context.Context, token string) (model.User, error) {
	return s.Sessions.UserDariToken(ctx, token)
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.Sessions.Hapus(ctx, token)
}

