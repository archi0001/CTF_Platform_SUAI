package models

import (
	"time"

	"gorm.io/gorm"
)

// команды
type Team struct {
	ID          uint   `gorm:"primarykey" json:"id"`
	Name        string `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Scores      int    `gorm:"default:0" json:"scores"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Members []*User  `gorm:"foreignKey:TeamID" json:"members,omitempty"`
	Events  []*Event `gorm:"many2many:event_teams;" json:"events,omitempty"`
}

// перед созданием
func (t *Team) BeforeCreate(tx *gorm.DB) error {
	if t.Scores < 0 {
		t.Scores = 0
	}
	if t.Name == "" {
		return gorm.ErrInvalidData
	}
	// Проверяем уникальность имени
	var count int64
	if err := tx.Model(&Team{}).Where("name = ?", t.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return gorm.ErrDuplicatedKey
	}
	return nil
}

// перед обновлением
func (t *Team) BeforeUpdate(tx *gorm.DB) error {
	if t.Scores < 0 {
		t.Scores = 0
	}
	// Проверяем уникальность имени при изменении
	var oldTeam Team
	if err := tx.First(&oldTeam, t.ID).Error; err == nil {
		if oldTeam.Name != t.Name {
			var count int64
			if err := tx.Model(&Team{}).Where("name = ? AND id != ?", t.Name, t.ID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return gorm.ErrDuplicatedKey
			}
		}
	}
	return nil
}

// перед удалением
func (t *Team) BeforeDelete(tx *gorm.DB) error {
	// Отвязываем всех участников от команды
	if err := tx.Model(&User{}).Where("team_id = ?", t.ID).Update("team_id", nil).Error; err != nil {
		return err
	}
	// Очищаем связи с событиями
	if err := tx.Model(t).Association("Events").Clear(); err != nil {
		return err
	}
	return nil
}

// для ответа с членами команды и событиями
type TeamResponse struct {
	ID          uint            `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Scores      int             `json:"scores"`
	CreatedAt   time.Time       `json:"created_at"`
	Members     []*UserResponse `json:"members,omitempty"`
	Events      []*Event        `json:"events,omitempty"`
}

// ToResponse преобразует Team в TeamResponse
func (t *Team) ToResponse() *TeamResponse {
	members := make([]*UserResponse, 0, len(t.Members))
	for _, member := range t.Members {
		members = append(members, member.ToResponse())
	}

	return &TeamResponse{
		ID:          t.ID,
		Name:        t.Name,
		Description: t.Description,
		Scores:      t.Scores,
		CreatedAt:   t.CreatedAt,
		Members:     members,
		Events:      t.Events,
	}
}

// для создания команды
type CreateTeamRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Description string `json:"description"`
}

// для обновления команды
type UpdateTeamRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// для добавления участника
type AddMemberRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}
