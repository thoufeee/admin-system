package consumers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/models"
	"github.com/thoufeee/admin-system/repository"
	"github.com/thoufeee/common-system/nats"

	"gorm.io/gorm"
)

type eventMetadataKey struct{}

// event data
type EventMetadata struct {
	EventType string
	Source    string
}

// store model
type AdminIdempotencyStore struct {
	db            *gorm.DB
	processedRepo *repository.ProcessedEventRepository
	logger        *slog.Logger
}

func NewAdminIdempotencyStore(
	db *gorm.DB,
	processedRepo *repository.ProcessedEventRepository,
	logger *slog.Logger,
) *AdminIdempotencyStore {
	return &AdminIdempotencyStore{
		db:            db,
		processedRepo: processedRepo,
		logger:        logger,
	}
}

var _ nats.IdempotencyStore = (*AdminIdempotencyStore)(nil)

func WithEventMetadata(
	ctx context.Context,
	metadata EventMetadata,
) context.Context {
	return context.WithValue(ctx, eventMetadataKey{}, metadata)
}

// process
func (s *AdminIdempotencyStore) ProcessOnce(
	ctx context.Context,
	eventID string,
	process func(context.Context) error,
) error {
	if eventID == "" {
		return fmt.Errorf("event ID is required")
	}

	if process == nil {
		return fmt.Errorf("event processor is required")
	}

	if s.db == nil || s.processedRepo == nil {
		return fmt.Errorf("database and processed-event repository are required")
	}

	if s.logger == nil {
		return fmt.Errorf("logger is required")
	}

	metadata, ok := ctx.Value(eventMetadataKey{}).(EventMetadata)
	if !ok || metadata.EventType == "" || metadata.Source == "" {
		return fmt.Errorf("valid event metadata is required")
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		created, err := s.processedRepo.CreateTx(
			ctx,
			tx,
			&models.ProcessedEvent{
				EventID:   eventID,
				EventType: metadata.EventType,
				Source:    metadata.Source,
			},
		)
		if err != nil {
			return fmt.Errorf("create processed event: %w", err)
		}

		if !created {
			s.logger.InfoContext(
				ctx,
				"duplicate event ignored",
				"event_id", eventID,
				"event_type", metadata.EventType,
			)
			return nil
		}

		// Pass the active transaction to the callback
		txCtx := repository.WithTx(ctx, tx)

		if err := process(txCtx); err != nil {
			return fmt.Errorf("process event %s: %w", eventID, err)
		}

		s.logger.InfoContext(
			ctx,
			"event processed transactionally",
			"event_id", eventID,
			"event_type", metadata.EventType,
		)

		return nil
	})
}
