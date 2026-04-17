package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create создает нового пользователя
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return pkgErrors.Wrap(err, "failed to create user")
	}
	return nil
}

// GetByID получает пользователя по ID
func (r *UserRepository) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Team").
		First(&user, id).Error

	if err == gorm.ErrRecordNotFound {
		return nil, pkgErrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user by id")
	}
	return &user, nil
}

// GetByEmail получает пользователя по email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("email = ?", email).
		First(&user).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user by email")
	}
	return &user, nil
}

// GetByNickname получает пользователя по никнейму
func (r *UserRepository) GetByNickname(ctx context.Context, nickname string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("nickname = ?", nickname).
		First(&user).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user by nickname")
	}
	return &user, nil
}

// GetByNicknameOrEmail получает пользователя по никнейму или email
func (r *UserRepository) GetByNicknameOrEmail(ctx context.Context, identifier string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("nickname = ? OR email = ?", identifier, identifier).
		First(&user).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get user by nickname or email")
	}
	return &user, nil
}

// Update обновляет пользователя
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	result := r.db.WithContext(ctx).Save(user)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to update user")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}

// UpdateFields обновляет отдельные поля
func (r *UserRepository) UpdateFields(ctx context.Context, id uint, fields map[string]interface{}) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(fields)

	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to update user fields")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}

// Postgres
func (r *UserRepository) GetAllPasswords(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Find(&users).Error
	return users, err
}
