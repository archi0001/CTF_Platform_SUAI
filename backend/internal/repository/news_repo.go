package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type NewsRepository struct {
	db *gorm.DB
}

func NewNewsRepository(db *gorm.DB) *NewsRepository {
	return &NewsRepository{db: db}
}

// Create создает новую новость
func (r *NewsRepository) Create(ctx context.Context, news *models.News) error {
	if err := r.db.WithContext(ctx).Create(news).Error; err != nil {
		return pkgErrors.Wrap(err, "failed to create news")
	}
	return nil
}

// GetByID получает новость по ID
func (r *NewsRepository) GetByID(ctx context.Context, id uint) (*models.News, error) {
	var news models.News
	err := r.db.WithContext(ctx).First(&news, id).Error

	if err == gorm.ErrRecordNotFound {
		return nil, pkgErrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get news by id")
	}
	return &news, nil
}

// GetAll получает все новости с пагинацией
func (r *NewsRepository) GetAll(ctx context.Context, limit, offset int) ([]*models.News, int64, error) {
	var news []*models.News
	var total int64

	if err := r.db.WithContext(ctx).Model(&models.News{}).Count(&total).Error; err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to count news")
	}

	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&news).Error

	if err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to get news")
	}
	return news, total, nil
}

// Update обновляет новость
func (r *NewsRepository) Update(ctx context.Context, news *models.News) error {
	result := r.db.WithContext(ctx).Save(news)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to update news")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}

// Delete удаляет новость
func (r *NewsRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&models.News{}, id)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to delete news")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}
