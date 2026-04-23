package main

import (
	"github.com/sirupsen/logrus"

	"github.com/tns/go-foaas/internal/config"
	"github.com/tns/go-foaas/internal/foaas"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		// We cannot use the config-backed logger because constructing config is what failed.
		logrus.WithError(err).Fatal("Failed to load configuration for FOAAS.")
	}
	logger := cfg.NewLogger()

	server := foaas.NewServer(cfg, logger)
	if err := server.Run(); err != nil {
		logger.WithError(err).Fatal("Failed to start the HTTP listener for FOAAS.")
	}
}
