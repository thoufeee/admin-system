package repository

import (
	"context"
	"fmt"

	"github.com/thoufeee/admin-system/models"
	"gorm.io/gorm"
)

// audit repo model
type AdminAuditRepository struct {
	DB *gorm.DB
}

func NewAdminAuditRepository(database *gorm.DB) *AdminAuditRepository {
	return &AdminAuditRepository{
		DB: database,
	}
}

// create
func (r *AdminAuditRepository) Create(
	ctx context.Context,
	audit *models.AdminAuditLog,
) error {
	if audit == nil {
		return fmt.Errorf("audit log cannot be nil")
	}

	if audit.ActorID == "" {
		return fmt.Errorf("actor ID is required")
	}

	if audit.Action == "" || audit.ResourceType == "" {
		return fmt.Errorf("action and resource type are required")
	}

	if err := r.DB.WithContext(ctx).Create(audit).Error; err != nil {
		return fmt.Errorf("failed to create admin audit log: %w", err)
	}

	return nil
}

// filter model
type AuditFilter struct {
	ActorID      string
	Action       string
	ResourceType string
	ResourceID   string
	Limit        int
	Offset       int
}

// list
func (r *AdminAuditRepository) List(
	ctx context.Context,
	filter AuditFilter,
) ([]models.AdminAuditLog, int64, error) {
	query := r.DB.WithContext(ctx).Model(&models.AdminAuditLog{})

	if filter.ActorID != "" {
		query = query.Where("actor_id = ?", filter.ActorID)
	}

	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}

	if filter.ResourceType != "" {
		query = query.Where("resource_type = ?", filter.ResourceType)
	}

	if filter.ResourceID != "" {
		query = query.Where("resource_id = ?", filter.ResourceID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var logs []models.AdminAuditLog

	err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error

	if err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve audit logs: %w", err)
	}

	return logs, total, nil
}
