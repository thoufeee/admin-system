package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/thoufeee/admin-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// model
type ProcessedEventRepository struct {
	DB *gorm.DB
}

func NewProcessedEventRepository(
	db *gorm.DB,
) *ProcessedEventRepository {
	return &ProcessedEventRepository{
		DB: db,
	}
}

// create
func (r *ProcessedEventRepository) CreateTx(
	ctx context.Context,
	tx *gorm.DB,
	event *models.ProcessedEvent,
) (bool, error) {

	if tx == nil {
		return false, fmt.Errorf("database transaction is required")
	}

	if event == nil || event.EventID == "" {
		return false, fmt.Errorf("valid event is required")
	}

	result := tx.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "event_id"}},
			DoNothing: true,
		}).
		Create(event)

	if result.Error != nil {
		return false, fmt.Errorf(
			"failed to record processed event: %w",
			result.Error,
		)
	}

	return result.RowsAffected == 1, nil
}

// Exists checks
func (r *ProcessedEventRepository) Exists(
	ctx context.Context,
	eventID string,
) (bool, error) {

	var count int64

	err := r.DB.WithContext(ctx).
		Model(&models.ProcessedEvent{}).
		Where("event_id = ?", eventID).
		Count(&count).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}

		return false, fmt.Errorf(
			"failed to check processed event: %w",
			err,
		)
	}

	return count > 0, nil
}
