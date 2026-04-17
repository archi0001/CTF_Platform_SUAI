package models

import (
	"time"

	"gorm.io/gorm"
)

type UserStatus string
type UserRole string

const (
	UserStatusActive  UserStatus = "active"
	UserStatusBanned  UserStatus = "banned"
	UserStatusPending UserStatus = "pending"

	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

// пользователь
type User struct {
	ID         uint       `gorm:"primarykey" json:"id"`
	Nickname   string     `gorm:"uniqueIndex;size:50;not null" json:"nickname"`
	Email      string     `gorm:"uniqueIndex;size:100;not null" json:"email"`
	University string     `gorm:"size:100" json:"university"`
	Status     UserStatus `gorm:"type:varchar(20);default:'active'" json:"status"`

	Role UserRole `gorm:"type:varchar(20);default:'user'" json:"role"`

	PasswordHash string `gorm:"size:255;not null" json:"-"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	TeamID *uint `gorm:"index" json:"team_id,omitempty"`
	Team   *Team `gorm:"foreignKey:TeamID" json:"team,omitempty"`
}

// перед созданием
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	if u.Role == "" {
		u.Role = UserRoleUser
	}
	return nil
}

// перед обновлением
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	return nil
}

// перед удалением (soft delete)
func (u *User) BeforeDelete(tx *gorm.DB) error {
	// Очищаем связь с командой при удалении
	if u.TeamID != nil {
		if err := tx.Model(u).Update("team_id", nil).Error; err != nil {
			return err
		}
	}
	return nil
}

// для регистрации
type RegisterRequest struct {
	Nickname     string `json:"nickname" binding:"required,min=3,max=50"`
	Email        string `json:"email" binding:"required,email"`
	University   string `json:"university"`
	Password string `json:"password" binding:"required,min=6"`
}

// для входа
type LoginRequest struct {
	Nickname     string `json:"nickname" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
}

// для обновления
type UpdateUserRequest struct {
	// Nickname   string `json:"nickname"`
	// Email      string `json:"email" binding:"omitempty,email"`
	University string `json:"university"`
}

// для ответа
type UserResponse struct {
	ID         uint       `json:"id"`
	Nickname   string     `json:"nickname"`
	Email      string     `json:"email"`
	University string     `json:"university"`
	Status     UserStatus `json:"status"`

	Role      UserRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	TeamID    *uint     `json:"team_id,omitempty"`
	Team      *Team     `json:"team,omitempty"`
}

// ToResponse преобразует User в UserResponse
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:         u.ID,
		Nickname:   u.Nickname,
		Email:      u.Email,
		University: u.University,
		Status:     u.Status,
		Role:       u.Role,
		CreatedAt:  u.CreatedAt,
		TeamID:     u.TeamID,
		Team:       u.Team,
	}
}
