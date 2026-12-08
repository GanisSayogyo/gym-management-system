package config

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GanisSayogyo/gym-management-system/app/service"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/middleware"
	"github.com/GanisSayogyo/gym-management-system/route"
)

func NewApp(
	logger *slog.Logger,
	pool *pgxpool.Pool,
	planService *service.MembershipPlanService,
	memberService *service.MemberService,
) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "Gym Management System",
		ErrorHandler: newErrorHandler(logger),
	})

	middleware.Register(app, logger)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "Gym Management System API is running",
		})
	})

	route.Register(app, pool, planService, memberService)

	app.Use(func(c *fiber.Ctx) error {
		return helper.Fail(c, fiber.StatusNotFound, "endpoint tidak ditemukan")
	})

	return app
}

func newErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		message := "terjadi error pada server"

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status = fiberErr.Code
			message = fiberErr.Message
		}

		logger.Error("unhandled_error",
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.String("error", err.Error()),
		)

		return helper.Fail(c, status, message)
	}
}
