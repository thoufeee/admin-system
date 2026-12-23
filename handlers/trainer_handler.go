package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/thoufeee/admin-system/services"
	"github.com/thoufeee/common-system/middleware"
)

// trainer handler model
type TrainerHandler struct {
	trainerService *services.TrainerService
	auditService   *services.AuditService
	logger         *slog.Logger
}

func NewTrainerHandler(
	trainerService *services.TrainerService,
	auditService *services.AuditService,
	logger *slog.Logger,
) *TrainerHandler {
	return &TrainerHandler{
		trainerService: trainerService,
		auditService:   auditService,
		logger:         logger,
	}
}

// helper get token
func (h *TrainerHandler) getToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
}

// GET pending trainers
func (h *TrainerHandler) ListPendingTrainers(c *gin.Context) {
	token := h.getToken(c)

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Authorization token is required",
		})
		return
	}

	limit := 20
	offset := 0

	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed <= 0 || parsed > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Limit must be between 1 and 100",
			})
			return
		}
		limit = parsed
	}

	if value := c.Query("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Offset must be zero or greater",
			})
			return
		}
		offset = parsed
	}

	result, err := h.trainerService.ListPendingTrainers(
		c.Request.Context(),
		token,
		limit,
		offset,
	)
	if err != nil {
		h.logger.ErrorContext(
			c.Request.Context(),
			"admin failed to list pending trainers",
			slog.Any("error", err),
		)

		c.JSON(http.StatusBadGateway, gin.H{
			"success": false,
			"message": "Unable to retrieve pending trainers",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// approve trainers
func (h *TrainerHandler) ApproveTrainer(c *gin.Context) {
	h.updateTrainerStatus(c, true)
}

// reject
func (h *TrainerHandler) RejectTrainer(c *gin.Context) {
	h.updateTrainerStatus(c, false)
}

// update
func (h *TrainerHandler) updateTrainerStatus(
	c *gin.Context,
	approve bool,
) {
	ctx := c.Request.Context()

	token := h.getToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Authorization token is required",
		})
		return
	}

	trainerID := c.Param("id")

	if _, err := uuid.Parse(trainerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid trainer ID",
		})
		return
	}

	actorID := middleware.GetUserID(ctx)
	if actorID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Admin identity not found",
		})
		return
	}

	var err error
	var action string
	var newStatus string

	if approve {
		action = "trainer.approved"
		newStatus = "APPROVED"

		err = h.trainerService.ApproveTrainer(
			ctx,
			token,
			trainerID,
		)
	} else {
		action = "trainer.rejected"
		newStatus = "REJECTED"

		err = h.trainerService.RejectTrainer(
			ctx,
			token,
			trainerID,
		)
	}

	if err != nil {
		h.logger.ErrorContext(
			ctx,
			"trainer status update failed",
			slog.String("trainer_id", trainerID),
			slog.String("admin_id", actorID),
			slog.String("action", action),
			slog.Any("error", err),
		)

		c.JSON(http.StatusBadGateway, gin.H{
			"success": false,
			"message": "Unable to update trainer status",
		})
		return
	}

	// Record the successful operation
	auditErr := h.auditService.Record(
		ctx,
		actorID,
		action,
		"trainer",
		trainerID,
		"Admin updated trainer status",
		map[string]interface{}{
			"status": newStatus,
		},
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if auditErr != nil {
		// Auth Service has already completed the operation
		h.logger.ErrorContext(
			ctx,
			"trainer status updated but audit logging failed",
			slog.String("trainer_id", trainerID),
			slog.String("admin_id", actorID),
			slog.Any("error", auditErr),
		)
	}

	h.logger.InfoContext(
		ctx,
		"admin trainer status updated",
		slog.String("trainer_id", trainerID),
		slog.String("admin_id", actorID),
		slog.String("status", newStatus),
	)

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"message":      "Trainer status updated successfully",
		"audit_logged": auditErr == nil,
	})
}
