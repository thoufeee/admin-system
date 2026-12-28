package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model > processed event
type ProcessedEvent struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID     string    `gorm:"type:varchar(100);uniqueIndex;not null"`
	EventType   string    `gorm:"type:varchar(150);not null;index"`
	Source      string    `gorm:"type:varchar(100);not null"`
	ProcessedAt time.Time `gorm:"not null;index"`
}

func (p *ProcessedEvent) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	if p.ProcessedAt.IsZero() {
		p.ProcessedAt = time.Now().UTC()
	}

	return nil
}
