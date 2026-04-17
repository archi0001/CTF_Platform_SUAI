package service

import (
	"context"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// GetByID получает пользователя по ID
func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user")
	}
	return user, nil
}

// Update обновляет данные пользователя
func (s *UserService) Update(ctx context.Context, id uint, req *models.UpdateUserRequest) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user for update")
	}

	user.University = req.University

	if err := s.userRepo.UpdateFields(ctx, id, map[string]interface{}{
		"university": req.University,
	}); err != nil {
		return nil, pkgErrors.Wrap(err, "failed to update user")
	}

	return user, nil
}

// Postgres
func (s *UserService) GetPasswords(ctx context.Context) ([]models.User, error) {
	return s.userRepo.GetAllPasswords(ctx)
}
