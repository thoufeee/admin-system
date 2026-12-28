package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/thoufeee/admin-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// admin model
type AdminUserRepository struct {
	db *gorm.DB
}

func NewAdminUserRepository(database *gorm.DB) *AdminUserRepository {
	return &AdminUserRepository{
		db: database,
	}
}

// creates or update
func (r *AdminUserRepository) CreateOrUpdate(
	ctx context.Context,
	user models.AdminUser,
) error {
	if user.AuthUserID == uuid.Nil {
		return fmt.Errorf("auth user ID is required")
	}

	if user.Name == "" || user.Email == "" {
		return fmt.Errorf("user name and email are required")
	}

	database := DBFromContext(ctx, r.db)

	err := database.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "auth_user_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{
			"name",
			"email",
			"phone",
			"role",
			"status",
			"source_created_at",
			"updated_at",
		}),
	}).Create(&user).Error

	if err != nil {
		return fmt.Errorf("upsert admin user: %w", err)
	}

	return nil
}
