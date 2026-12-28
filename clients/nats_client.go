package clients

import (
	"fmt"
	"log/slog"

	"github.com/thoufeee/admin-system/config"
	"github.com/thoufeee/common-system/nats"
)

// nats client
func NewNATSClient(
	cfg *config.Config,
	logger *slog.Logger,
) (*nats.Client, error) {

	natsConfig := nats.Config{
		URL:            cfg.NATSURL,
		ClientName:     cfg.NATSClientName,
		ConnectTimeout: cfg.NATSConnectTimeout,
		ReconnectWait:  cfg.NATSReconnectWait,
		MaxReconnects:  cfg.NATSMaxReconnects,
	}

	client, err := nats.NewClient(natsConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("initialize admin NATS client: %w", err)
	}

	logger.Info(
		"admin NATS client initialized",
		slog.String("client", cfg.NATSClientName),
	)

	return client, nil
}
