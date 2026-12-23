package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/models"
	"github.com/thoufeee/admin-system/repository"
)

// audit service model
type AuditService struct {
	auditRepo *repository.AdminAuditRepository
	logger    *slog.Logger
}

func NewAuditService(
	auditRepo *repository.AdminAuditRepository,
	logger *slog.Logger,
) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
		logger:    logger,
	}
}

// create
func (s *AuditService) Record(
	ctx context.Context,
	actorID string,
	action string,
	resourceType string,
	resourceID string,
	description string,
	metadata map[string]interface{},
	ipAddress string,
	userAgent string,
) error {

	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal audit metadata: %w", err)
	}

	audit := &models.AdminAuditLog{
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Description:  description,
		Metadata:     metadataJSON,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	if err := s.auditRepo.Create(ctx, audit); err != nil {
		s.logger.ErrorContext(
			ctx,
			"failed to create admin audit log",
			slog.String("actor_id", actorID),
			slog.String("action", action),
			slog.String("resource_type", resourceType),
			slog.String("resource_id", resourceID),
			slog.Any("error", err),
		)

		return fmt.Errorf("failed to record admin audit: %w", err)
	}

	s.logger.InfoContext(
		ctx,
		"admin audit log created",
		slog.String("actor_id", actorID),
		slog.String("action", action),
		slog.String("resource_type", resourceType),
		slog.String("resource_id", resourceID),
	)

	return nil
}
