package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

// Create создает новое событие
func (r *EventRepository) Create(ctx context.Context, event *models.Event) error {
	if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
		return pkgErrors.Wrap(err, "failed to create event")
	}
	return nil
}

// GetByID получает событие по ID
func (r *EventRepository) GetByID(ctx context.Context, id uint) (*models.Event, error) {
	var event models.Event
	err := r.db.WithContext(ctx).
		Preload("Teams").
		First(&event, id).Error

	if err == gorm.ErrRecordNotFound {
		return nil, pkgErrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get event by id")
	}
	return &event, nil
}

// GetAll получает все события с пагинацией
func (r *EventRepository) GetAll(ctx context.Context, limit, offset int) ([]*models.Event, int64, error) {
	var events []*models.Event
	var total int64

	if err := r.db.WithContext(ctx).Model(&models.Event{}).Count(&total).Error; err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to count events")
	}

	err := r.db.WithContext(ctx).
		Preload("Teams").
		Limit(limit).
		Offset(offset).
		Order("date DESC").
		Find(&events).Error

	if err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to get events")
	}
	return events, total, nil
}

// Update обновляет событие
func (r *EventRepository) Update(ctx context.Context, event *models.Event) error {
	result := r.db.WithContext(ctx).Save(event)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to update event")
	}
	if result.RowsAffected == 0 {
		return pkgErrors.ErrNotFound
	}
	return nil
}

// Delete удаляет событие
func (r *EventRepository) Delete(ctx context.Context, id uint) error {
	var event models.Event
	if err := r.db.WithContext(ctx).First(&event, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return pkgErrors.ErrNotFound
		}
		return pkgErrors.Wrap(err, "failed to fetch event for deletion")
	}

	result := r.db.WithContext(ctx).Delete(&event)
	if result.Error != nil {
		return pkgErrors.Wrap(result.Error, "failed to delete event")
	}
	return nil
}

// CreateCredential создаёт учётные данные для пользователя на событие
func (r *EventRepository) CreateCredential(ctx context.Context, cred *models.EventCredential) error {
	if err := r.db.WithContext(ctx).Create(cred).Error; err != nil {
		return pkgErrors.Wrap(err, "failed to create credential")
	}
	return nil
}

// GetCredential возвращает учётные данные пользователя для события по nickname
func (r *EventRepository) GetCredential(ctx context.Context, eventID uint, nickname string) (*models.EventCredential, error) {
	var cred models.EventCredential
	err := r.db.WithContext(ctx).
		Where("event_id = ? AND nickname = ?", eventID, nickname).
		First(&cred).Error
	if err == gorm.ErrRecordNotFound {
		return nil, pkgErrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get credential")
	}
	return &cred, nil
}
