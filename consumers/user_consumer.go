package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/admin-system/models"
	"github.com/thoufeee/admin-system/repository"
	"github.com/thoufeee/common-system/nats"
)

// consumer model
type UserConsumer struct {
	userRepo *repository.AdminUserRepository
	logger   *slog.Logger
}

func NewUserConsumer(
	userRepo *repository.AdminUserRepository,
	logger *slog.Logger,
) *UserConsumer {
	return &UserConsumer{
		userRepo: userRepo,
		logger:   logger,
	}
}

// processes user.created events
func (c *UserConsumer) HandleUserCreated(
	ctx context.Context,
	event nats.Event,
) error {
	if event.Type != nats.SubjectUserCreated {
		return fmt.Errorf("unexpected event type: %s", event.Type)
	}

	var payload nats.UserCreatedPayload

	data, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal user payload: %w", err)
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("decode user payload: %w", err)
	}

	userID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	if payload.Name == "" || payload.Email == "" {
		return fmt.Errorf("user name and email are required")
	}

	if payload.Role == "" || payload.Status == "" {
		return fmt.Errorf("user role and status are required")
	}

	createdAt := payload.CreatedAt
	if createdAt.IsZero() {
		return fmt.Errorf("user created_at is required")
	}

	updatedAt := payload.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}

	user := models.AdminUser{
		AuthUserID:      userID,
		Name:            payload.Name,
		Email:           payload.Email,
		Age:             payload.Age,
		Phone:           payload.Phone,
		Role:            payload.Role,
		Status:          payload.Status,
		ProfileImage:    payload.ProfileImage,
		SourceCreatedAt: createdAt,
		UpdatedAt:       updatedAt,
		CreatedAt:       time.Now().UTC(),
	}

	if err := c.userRepo.CreateOrUpdate(ctx, user); err != nil {
		return fmt.Errorf("save admin user projection: %w", err)
	}

	c.logger.Info(
		"admin user projection updated",
		"user_id", payload.UserID,
		"event_id", event.ID,
		"role", payload.Role,
	)

	return nil
}
