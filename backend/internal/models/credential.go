package models

import "time"

// EventCredential хранит учётные данные пользователя для конкретного события
type EventCredential struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	EventID     uint      `gorm:"not null;index" json:"event_id"`
	Nickname    string    `gorm:"size:50;not null;index" json:"nickname"`
	CtfLogin    string    `gorm:"size:100;not null" json:"ctf_login"`
	CtfPassword string    `gorm:"size:255;not null" json:"ctf_password"`
	CreatedAt   time.Time `json:"created_at"`
}

// EventCredentialResponse — ответ с учётными данными
type EventCredentialResponse struct {
	CtfLogin    string `json:"ctf_login"`
	CtfPassword string `json:"ctf_password"`
}

// CreateCredentialRequest — запрос на создание учётных данных
type CreateCredentialRequest struct {
	EventID     uint   `json:"event_id" binding:"required"`
	Nickname    string `json:"nickname" binding:"required"`
	CtfLogin    string `json:"ctf_login" binding:"required"`
	CtfPassword string `json:"ctf_password" binding:"required"`
}
