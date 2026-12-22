package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/clients"
)

// trainer model
type TrainerService struct {
	authClient *clients.AuthClient
	logger     *slog.Logger
}

func NewTrainerService(
	authClient *clients.AuthClient,
	logger *slog.Logger,
) *TrainerService {
	return &TrainerService{
		authClient: authClient,
		logger:     logger,
	}
}

// list pending trainers
func (s *TrainerService) ListPendingTrainers(
	ctx context.Context,
	token string,
	limit int,
	offset int,
) (*clients.PendingTrainersResponse, error) {

	result, err := s.authClient.ListPendingTrainers(
		ctx,
		token,
		limit,
		offset,
	)
	if err != nil {
		s.logger.ErrorContext(
			ctx,
			"failed to retrieve pending trainers from auth service",
			slog.Int("limit", limit),
			slog.Int("offset", offset),
			slog.Any("error", err),
		)

		return nil, fmt.Errorf("failed to retrieve pending trainers: %w", err)
	}

	s.logger.InfoContext(
		ctx,
		"pending trainers retrieved successfully",
		slog.Int64("total", result.Data.Total),
		slog.Int("limit", result.Data.Limit),
		slog.Int("offset", result.Data.Offset),
	)

	return result, nil
}

// approve trainers
func (s *TrainerService) ApproveTrainer(
	ctx context.Context,
	token string,
	trainerID string,
) error {

	if err := s.authClient.ApproveTrainer(ctx, token, trainerID); err != nil {
		s.logger.ErrorContext(
			ctx,
			"failed to approve trainer through auth service",
			slog.String("trainer_id", trainerID),
			slog.Any("error", err),
		)

		return fmt.Errorf("failed to approve trainer: %w", err)
	}

	s.logger.InfoContext(
		ctx,
		"trainer approved successfully",
		slog.String("trainer_id", trainerID),
	)

	return nil
}

// reject trainers
func (s *TrainerService) RejectTrainer(
	ctx context.Context,
	token string,
	trainerID string,
) error {

	if err := s.authClient.RejectTrainer(ctx, token, trainerID); err != nil {
		s.logger.ErrorContext(
			ctx,
			"failed to reject trainer through auth service",
			slog.String("trainer_id", trainerID),
			slog.Any("error", err),
		)

		return fmt.Errorf("failed to reject trainer: %w", err)
	}

	s.logger.InfoContext(
		ctx,
		"trainer rejected successfully",
		slog.String("trainer_id", trainerID),
	)

	return nil
}
