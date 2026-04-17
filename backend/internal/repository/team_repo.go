package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// Create создает новую команду
func (r *TeamRepository) Create(ctx context.Context, team *models.Team) error {
	if err := r.db.WithContext(ctx).Create(team).Error; err != nil {
		return pkgErrors.Wrap(err, "failed to create team")
	}
	return nil
}

// GetByID получает команду по ID
func (r *TeamRepository) GetByID(ctx context.Context, id uint) (*models.Team, error) {
	var team models.Team
	err := r.db.WithContext(ctx).
		Preload("Members").
		First(&team, id).Error

	if err == gorm.ErrRecordNotFound {
		return nil, pkgErrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get team by id")
	}
	return &team, nil
}

// GetByName получает команду по имени
func (r *TeamRepository) GetByName(ctx context.Context, name string) (*models.Team, error) {
	var team models.Team
	err := r.db.WithContext(ctx).
		Where("name = ?", name).
		First(&team).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get team by name")
	}
	return &team, nil
}

// Update обновляет команду
func (r *TeamRepository) Update(ctx context.Context, team *models.Team) error {
	result := r.db.WithContext(ctx).Save(team)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to update team")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}

// Delete удаляет команду
func (r *TeamRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&models.Team{}, id)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to delete team")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}
