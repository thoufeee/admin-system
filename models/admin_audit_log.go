package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// admin audit model
type AdminAuditLog struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	ActorID      string `gorm:"type:varchar(100);not null;index"`
	Action       string `gorm:"type:varchar(100);not null;index"`
	ResourceType string `gorm:"type:varchar(100);not null;index"`
	ResourceID   string `gorm:"type:varchar(100);index"`

	Description string `gorm:"type:text"`
	Metadata    []byte `gorm:"type:jsonb"`

	IPAddress string `gorm:"type:varchar(50)"`
	UserAgent string `gorm:"type:text"`

	CreatedAt time.Time `gorm:"not null;index"`
}

// helper to create id
func (a *AdminAuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
