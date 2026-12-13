package service

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
)

func mapRepositoryError(err error) (status int, message string, known bool) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return fiber.StatusNotFound, "data tidak ditemukan", true
	case errors.Is(err, repository.ErrAlreadyCheckedOut):
		return fiber.StatusConflict, "kehadiran sudah check-out", true
	case errors.Is(err, repository.ErrDuplicate):
		return fiber.StatusConflict, "data sudah ada", true
	case errors.Is(err, repository.ErrForeignKeyViolation):
		return fiber.StatusConflict,
			"data masih berelasi dengan data lain atau relasinya tidak valid", true
	case errors.Is(err, repository.ErrInvalidID):
		return fiber.StatusBadRequest, "id tidak valid", true
	case errors.Is(err, repository.ErrCheckViolation):
		return fiber.StatusUnprocessableEntity, "data melanggar aturan tabel", true
	default:
		return 0, "", false
	}
}

func referenceError(err error, message string) error {
	if errors.Is(err, repository.ErrNotFound) {
		return fiber.NewError(fiber.StatusUnprocessableEntity, message)
	}
	return err
}

func translateError(c *fiber.Ctx, err error, generalMessage string) error {
	var requestErr *fiber.Error
	if errors.As(err, &requestErr) {
		return helper.Fail(c, requestErr.Code, requestErr.Message)
	}

	if status, message, known := mapRepositoryError(err); known {
		return helper.Fail(c, status, message)
	}

	slog.Error("repository_error",
		slog.String("path", c.Path()),
		slog.String("error", err.Error()),
	)

	return helper.Fail(c, fiber.StatusInternalServerError, generalMessage)
}
