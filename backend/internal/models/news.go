package models

import (
	"time"

	"gorm.io/gorm"
)

// новости
type News struct {
	ID      uint   `gorm:"primarykey" json:"id"`
	Title   string `gorm:"size:200;not null" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`
	NewsID  string `gorm:"uniqueIndex;size:100" json:"news_id,omitempty"`
	Key     string `gorm:"size:100" json:"key,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// перед созданием
func (n *News) BeforeCreate(tx *gorm.DB) error {
	if n.Title == "" {
		return gorm.ErrInvalidData
	}
	if n.Content == "" {
		return gorm.ErrInvalidData
	}
	if n.NewsID == "" {
		n.NewsID = n.Title
	}
	return nil
}

// перед обновлением
func (n *News) BeforeUpdate(tx *gorm.DB) error {
	if n.Title == "" {
		return gorm.ErrInvalidData
	}
	if n.Content == "" {
		return gorm.ErrInvalidData
	}
	return nil
}

// перед удалением
func (n *News) BeforeDelete(tx *gorm.DB) error {
	return nil
}

// для ответа
type NewsResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	NewsID    string    `json:"news_id,omitempty"`
	Key       string    `json:"key,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToResponse преобразует News в NewsResponse
func (n *News) ToResponse() *NewsResponse {
	return &NewsResponse{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		NewsID:    n.NewsID,
		Key:       n.Key,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
}

// для создания новости
type CreateNewsRequest struct {
	Title   string `json:"title" binding:"required,min=3,max=200"`
	Content string `json:"content" binding:"required,min=10"`
	NewsID  string `json:"news_id" binding:"omitempty,max=100"`
	Key     string `json:"key" binding:"omitempty,max=100"`
}

// для обновления новости
type UpdateNewsRequest struct {
	Title   string `json:"title" binding:"omitempty,min=3,max=200"`
	Content string `json:"content" binding:"omitempty,min=10"`
	NewsID  string `json:"news_id" binding:"omitempty,max=100"`
	Key     string `json:"key" binding:"omitempty,max=100"`
}

// для ответа со списком новостей
type GetNewsResponse struct {
	Data   []*NewsResponse `json:"data"`
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}
