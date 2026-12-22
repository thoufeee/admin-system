package routes

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thoufeee/admin-system/config"
	"github.com/thoufeee/admin-system/handlers"
	"github.com/thoufeee/common-system/constants"
	"github.com/thoufeee/common-system/middleware"
)

// Register registers all Admin Service routes
func Register(
	router *gin.Engine,
	cfg *config.Config,
	trainerHandler *handlers.TrainerHandler,
	logger *slog.Logger,
) {
	// Protected admin routes
	admin := router.Group("/api/v1/admin")

	admin.Use(
		middleware.Authentication(cfg.JWTSECRET),
		middleware.RequireRoles(constants.RoleAdmin),
	)

	// Trainer management
	trainers := admin.Group("/trainers")
	{
		trainers.GET("/pending", trainerHandler.ListPendingTrainers)
		trainers.PUT("/:id/approve", trainerHandler.ApproveTrainer)
		trainers.PUT("/:id/reject", trainerHandler.RejectTrainer)
	}

	logger.Info("admin routes registered")
}

// SlogLogger logs HTTP requests using structured slog
func SlogLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		logger.InfoContext(
			c.Request.Context(),
			"HTTP request completed",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.String("client_ip", c.ClientIP()),
			slog.Duration("duration", time.Since(start)),
		)
	}
}
