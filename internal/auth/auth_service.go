package main

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo   Repo
	secret string
}

func NewAuthService(r Repo, cfg Config) *AuthService {
	return &AuthService{repo: r, secret: cfg.JWTSecret}
}

func (s *AuthService) Register(ctx context.Context, fullName, email, password string) (*User, error) {
	// check existing
	_, err := s.repo.FindUserByEmail(ctx, email)
	if err == nil {
		return nil, errors.New("email already registered")
	}
	// hash
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &User{FullName: fullName, Email: email, PasswordHash: string(h)}
	if err := s.repo.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Authenticate(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	// create jwt
	claims := jwt.MapClaims{
		"sub":   u.ID,
		"email": u.Email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}
	return ss, nil
}
