package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thoufeee/admin-system/clients"
	"github.com/thoufeee/admin-system/config"
	"github.com/thoufeee/admin-system/consumers"
	"github.com/thoufeee/admin-system/db"
	"github.com/thoufeee/admin-system/handlers"
	"github.com/thoufeee/admin-system/repository"
	"github.com/thoufeee/admin-system/routes"
	"github.com/thoufeee/admin-system/services"
	"github.com/thoufeee/common-system/nats"
)

// entry
func main() {
	if err := run(); err != nil {
		slog.Error("admin service stopped with error", "error", err)
		os.Exit(1)
	}
}

// run
func run() error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("configuration failed: %w", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	database, err := db.ConnectPostgres(cfg, log)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer db.ClosePostgres(log)

	if err := db.RunMigrations(database, log); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	//  NATS connection
	natsClient, err := clients.NewNATSClient(cfg, log)
	if err != nil {
		return fmt.Errorf("NATS connection failed: %w", err)
	}

	defer func() {
		if err := natsClient.Close(); err != nil {
			log.Error(
				"failed to close NATS connection",
				slog.Any("error", err),
			)
		}
	}()

	// Auth Service client
	authClient := clients.NewAuthClient(cfg.AuthServiceURL)

	// repository
	auditRepo := repository.NewAdminAuditRepository(database)
	userRepo := repository.NewAdminUserRepository(database)
	processedEventRepo := repository.NewProcessedEventRepository(database)

	// idemoptency
	idempotencyStore := consumers.NewAdminIdempotencyStore(
		database,
		processedEventRepo,
		log,
	)
	// consumer
	userConsumer := consumers.NewUserConsumer(
		userRepo,
		log,
	)

	userConsumerConfig := nats.ConsumerConfig{
		Stream:        "FITNESS_EVENTS",
		Durable:       "admin-user-created",
		Subject:       nats.SubjectUserCreated,
		MaxDeliver:    5,
		AckWait:       30 * time.Second,
		MaxAckPending: 100,
		Source:        cfg.NATSClientName,
		RetryDelay:    5 * time.Second,
		Store:         idempotencyStore,
	}

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()

	consumerErrors := natsClient.StartConsumer(
		consumerCtx,
		userConsumerConfig,
		userConsumer.HandleUserCreated,
		log,
	)

	// Services
	trainerService := services.NewTrainerService(
		authClient,
		log,
	)

	auditService := services.NewAuditService(
		auditRepo,
		log,
	)

	// Handlers
	trainerHandler := handlers.NewTrainerHandler(
		trainerService,
		auditService,
		log,
	)

	// Router
	router := gin.New()
	router.Use(
		gin.Recovery(),
		routes.SlogLogger(log),
	)

	// Health endpoint
	router.GET("/health", func(c *gin.Context) {
		sqlDB, dbErr := database.DB()

		if dbErr != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "disconnected",
				"nats":     natsClient.Health(),
			})
			return
		}

		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "disconnected",
				"nats":     natsClient.Health(),
			})
			return
		}

		natsHealthy := natsClient.Health()

		if !natsHealthy {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "connected",
				"nats":     false,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"service":  "admin-service",
			"database": "connected",
			"nats":     true,
		})
	})

	// Register application routes
	routes.Register(
		router,
		cfg,
		trainerHandler,
		log,
	)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		log.Info(
			"admin HTTP server started",
			slog.String("port", cfg.AppPort),
		)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")

	case err := <-serverErr:
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("HTTP shutdown failed: %w", err)
	}

	log.Info("admin service stopped gracefully")
	return nil
}
