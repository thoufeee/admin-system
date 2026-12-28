package db

import (
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/models"
	"gorm.io/gorm"
)

// migrations
func RunMigrations(database *gorm.DB, log *slog.Logger) error {
	err := database.AutoMigrate(
		&models.AdminAuditLog{},
		&models.ProcessedEvent{},
		&models.AdminUser{},
	)
	if err != nil {
		log.Error("database migration failed", "error", err)
		return fmt.Errorf("admin database migration failed: %w", err)
	}

	log.Info("database migrations completed successfully")
	return nil
}
