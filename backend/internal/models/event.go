package models

import (
	"time"

	"gorm.io/gorm"
)

type EventStatus string

const (
	EventStatusDraft   EventStatus = "draft"
	EventStatusOpen    EventStatus = "open"
	EventStatusClosed  EventStatus = "closed"
	EventStatusOngoing EventStatus = "ongoing"
)

// ивенты
type Event struct {
	ID          uint        `gorm:"primarykey" json:"id"`
	Title       string      `gorm:"size:200;not null" json:"title"`
	Description string      `gorm:"type:text" json:"description"`
	Date        time.Time   `gorm:"not null" json:"date"`
	Location    string      `gorm:"size:200" json:"location"`
	Status      EventStatus `gorm:"type:varchar(20);default:'draft'" json:"status"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Teams []*Team `gorm:"many2many:event_teams;" json:"teams,omitempty"`
}

// перед созданием
func (e *Event) BeforeCreate(tx *gorm.DB) error {
	if e.Status == "" {
		e.Status = EventStatusDraft
	}
	if e.Date.IsZero() {
		e.Date = time.Now().AddDate(0, 1, 0) // По умолчанию через месяц
	}
	return nil
}

// перед обновлением
func (e *Event) BeforeUpdate(tx *gorm.DB) error {
	// Нельзя перевести закрытое событие в другой статус
	var oldEvent Event
	if err := tx.First(&oldEvent, e.ID).Error; err == nil {
		if oldEvent.Status == EventStatusClosed && e.Status != EventStatusClosed {
			return gorm.ErrInvalidData
		}
	}
	return nil
}

// перед удалением
func (e *Event) BeforeDelete(tx *gorm.DB) error {
	// Очищаем связи с командами перед удалением (many2many)
	if err := tx.Model(e).Association("Teams").Clear(); err != nil {
		return err
	}

	// Удаляем все учетные данные, связанные с этим ивентом (foreign key fix)
	if err := tx.Where("event_id = ?", e.ID).Delete(&EventCredential{}).Error; err != nil {
		return err
	}

	return nil
}

// для ответа
type EventResponse struct {
	ID          uint            `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Date        time.Time       `json:"date"`
	Location    string          `json:"location"`
	Status      EventStatus     `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Teams       []*TeamResponse `json:"teams,omitempty"`
}

// преобразует Event в EventResponse
func (e *Event) ToResponse() *EventResponse {
	teams := make([]*TeamResponse, 0, len(e.Teams))
	for _, team := range e.Teams {
		teams = append(teams, team.ToResponse())
	}

	return &EventResponse{
		ID:          e.ID,
		Title:       e.Title,
		Description: e.Description,
		Date:        e.Date,
		Location:    e.Location,
		Status:      e.Status,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
		Teams:       teams,
	}
}

// для создания события
type CreateEventRequest struct {
	Title       string      `json:"title" binding:"required"`
	Description string      `json:"description"`
	Date        time.Time   `json:"date" binding:"required"`
	Location    string      `json:"location"`
	Status      EventStatus `json:"status"`
}

// для обновления события
type UpdateEventRequest struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Date        *time.Time  `json:"date"`
	Location    string      `json:"location"`
	Status      EventStatus `json:"status"`
}

// для регистрации команды
type RegisterTeamRequest struct {
	TeamID uint `json:"team_id" binding:"required"`
}

// для ответа со списком событий
type GetEventsResponse struct {
	Data  []*EventResponse `json:"data"`
	Count int              `json:"count"`
}
