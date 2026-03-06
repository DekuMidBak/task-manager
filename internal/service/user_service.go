package service

import (
	"context"
	"errors"

	"github.com/DekuMidBak/task-manager/internal/models"
	"github.com/DekuMidBak/task-manager/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, user *models.Users) error {
	if user.Username == "" || user.Role == "" {
		return errors.New("username and role cannot be empty")
	}

	existing, _ := s.repo.GetByUsername(ctx, user.Username)
	if existing != nil {
		return errors.New("username already exists")
	}

	return s.repo.Create(ctx, user)
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*models.Users, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]*models.Users, error) {
	return s.repo.GetAll(ctx)
}

func (s *UserService) UpdateUser(ctx context.Context, user *models.Users) (*models.Users, error) {
	if user.Username == "" || user.Role == "" {
		return nil, errors.New("username and role cannot be empty")
	}
	return s.repo.Update(ctx, user)
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return s.repo.Delete(ctx, id)
}