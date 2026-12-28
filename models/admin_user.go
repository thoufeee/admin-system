package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// admin model
type AdminUser struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	AuthUserID      uuid.UUID `gorm:"type:uuid;uniqueIndex;not null"`
	Name            string    `gorm:"type:varchar(150);not null"`
	Email           string    `gorm:"type:varchar(255);index"`
	Phone           string    `gorm:"type:varchar(30);index"`
	Role            string    `gorm:"type:varchar(50);not null;index"`
	Status          string    `gorm:"type:varchar(50);not null;index"`
	SourceCreatedAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
}

func (u *AdminUser) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
