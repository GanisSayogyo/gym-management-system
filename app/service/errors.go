package service

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
)

func translateError(c *fiber.Ctx, err error, generalMessage string) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.Fail(c, fiber.StatusNotFound, "data tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicate):
		return helper.Fail(c, fiber.StatusConflict, "data sudah ada")
	default:
		slog.Error("repository_error",
			slog.String("path", c.Path()),
			slog.String("error", err.Error()),
		)

		return helper.Fail(c, fiber.StatusInternalServerError, generalMessage)
	}
}