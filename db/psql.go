package db

import (
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// psql connection
func ConnectPostgres(
	cfg *config.Config,
	log *slog.Logger,
) (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
		cfg.DBTimezone,
	)

	database, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		},
	)
	if err != nil {
		log.Error("failed to connect to PostgreSQL", "error", err)
		return nil, fmt.Errorf("postgres connection failed: %w", err)
	}

	sqlDB, err := database.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get SQL database: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("postgres ping failed: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	DB = database

	log.Info("PostgreSQL connected successfully",
		"database", cfg.DBName,
	)

	return database, nil
}

// close psql
func ClosePostgres(log *slog.Logger) error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Close(); err != nil {
		log.Error("failed to close PostgreSQL", "error", err)
		return err
	}

	log.Info("PostgreSQL connection closed")
	return nil
}
