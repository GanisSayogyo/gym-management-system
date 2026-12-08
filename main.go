package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/GanisSayogyo/gym-management-system/config"
	"github.com/GanisSayogyo/gym-management-system/database"
)

func main() {
	config.LoadEnv()

	logger := config.NewLogger()
	logger.Info("Gym Management System starting")

	if err := run(logger); err != nil {
		logger.Error("Application terminated", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx := context.Background()

	pool, err := database.NewPool(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	logger.Info("Database connection established successfully")

	app := config.NewApp()

	logger.Info(
		"Fiber application initialized",
		"app_name", app.Config().AppName,
	)

	port := config.GetEnv("APP_PORT", "3000")

	logger.Info("HTTP server starting", "port", port)

	if err := app.Listen(":" + port); err != nil {
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	return nil
}
