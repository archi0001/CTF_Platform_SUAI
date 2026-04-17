package service

import (
	"context"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type EventService struct {
	eventRepo *repository.EventRepository
}

func NewEventService(eventRepo *repository.EventRepository) *EventService {
	return &EventService{
		eventRepo: eventRepo,
	}
}

// GetAll получает все события
func (s *EventService) GetAll(ctx context.Context, limit, offset int) ([]*models.Event, int64, error) {
	events, total, err := s.eventRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, pkgErrors.Wrap(err, "failed to get events")
	}
	return events, total, nil
}

// CreateCredential создаёт учётные данные для пользователя на событие
func (s *EventService) CreateCredential(ctx context.Context, req *models.CreateCredentialRequest) (*models.EventCredential, error) {
	cred := &models.EventCredential{
		EventID:     req.EventID,
		Nickname:    req.Nickname,
		CtfLogin:    req.CtfLogin,
		CtfPassword: req.CtfPassword,
	}
	if err := s.eventRepo.CreateCredential(ctx, cred); err != nil {
		return nil, pkgErrors.Wrap(err, "failed to create credential")
	}
	return cred, nil
}

// GetCredential возвращает учётные данные пользователя для события
func (s *EventService) GetCredential(ctx context.Context, eventID uint, nickname string) (*models.EventCredential, error) {
	cred, err := s.eventRepo.GetCredential(ctx, eventID, nickname)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get credential")
	}
	return cred, nil
}

// Create создаёт новое событие
func (s *EventService) Create(ctx context.Context, req *models.CreateEventRequest) (*models.Event, error) {
	event := &models.Event{
		Title:       req.Title,
		Description: req.Description,
		Date:        req.Date,
		Location:    req.Location,
		Status:      req.Status,
	}
	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, pkgErrors.Wrap(err, "failed to create event")
	}
	return event, nil
}

// Update обновляет событие
func (s *EventService) Update(ctx context.Context, id uint, req *models.UpdateEventRequest) (*models.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to find event for update")
	}

	if req.Title != "" {
		event.Title = req.Title
	}
	if req.Description != "" {
		event.Description = req.Description
	}
	if req.Date != nil {
		event.Date = *req.Date
	}
	if req.Location != "" {
		event.Location = req.Location
	}
	if req.Status != "" {
		event.Status = req.Status
	}

	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, pkgErrors.Wrap(err, "failed to update event")
	}
	return event, nil
}

// Delete удаляет событие
func (s *EventService) Delete(ctx context.Context, id uint) error {
	if err := s.eventRepo.Delete(ctx, id); err != nil {
		return pkgErrors.Wrap(err, "failed to delete event")
	}
	return nil
}
