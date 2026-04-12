package service

import (
	"context"

	"github.com/google/uuid"

	"taskflow/internal/repository"
	"taskflow/internal/utils"
)

type AuthService struct {
	repo   *repository.UserRepository
	secret string
}

func NewAuthService(repo *repository.UserRepository, secret string) *AuthService {
	return &AuthService{repo: repo, secret: secret}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (interface{}, error) {
	hashed, err := utils.HashPassword(password)
	if err != nil {
		return "", err
	}

	user := repository.User{
		ID:       uuid.New(),
		Name:     name,
		Email:    email,
		Password: hashed,
	}

	return s.repo.CreateUser(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if !utils.CheckPassword(password, user.Password) {
		return "", err
	}

	token, err := utils.GenerateToken(user.ID.String(), user.Email, s.secret)
	if err != nil {
		return "", err
	}

	return token, nil
}
