package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/app/service"
	"github.com/GanisSayogyo/gym-management-system/config"
	"github.com/GanisSayogyo/gym-management-system/database"
	"github.com/GanisSayogyo/gym-management-system/route"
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

	jwtConfig, err := config.LoadJWT()
	if err != nil {
		return fmt.Errorf("invalid JWT configuration: %w", err)
	}

	gymLocation, err := time.LoadLocation(config.GetEnv("GYM_TIMEZONE", "Asia/Jakarta"))
	if err != nil {
		return fmt.Errorf("invalid GYM_TIMEZONE: %w", err)
	}

	pool, err := database.NewPool(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	logger.Info("Database connection established successfully")

	userRepository := repository.NewUserRepository(pool)
	authService := service.NewAuthService(userRepository, jwtConfig.Secret, jwtConfig.TTL)

	planRepository := repository.NewMembershipPlanRepository(pool)
	planService := service.NewMembershipPlanService(planRepository)

	memberRepository := repository.NewMemberRepository(pool)
	memberService := service.NewMemberService(memberRepository)

	app := config.NewApp(logger, pool, route.Dependencies{
		JWTSecret:   jwtConfig.Secret,
		Auth:        authService,
		Plans:       planService,
		Members:     memberService,
		Memberships: service.NewMembershipService(pool, gymLocation),
		Trainers:    service.NewTrainerService(repository.NewTrainerRepository(pool), userRepository),
		Schedules:   service.NewTrainingScheduleService(pool),
		Attendances: service.NewAttendanceService(
			repository.NewAttendanceRepository(pool), memberRepository, repository.NewMembershipRepository(pool), gymLocation,
		),
	})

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
