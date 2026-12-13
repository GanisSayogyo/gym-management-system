package service

import (
	"context"

	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/gofiber/fiber/v2"
)

func listResource[T any](c *fiber.Ctx, find func(context.Context) ([]T, error), resource string) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	items, err := find(ctx)
	if err != nil {
		return translateError(c, err, "gagal mengambil daftar "+resource)
	}
	return helper.Success(c, fiber.StatusOK, "daftar "+resource+" berhasil diambil", items)
}

func getResource[T any](c *fiber.Ctx, find func(context.Context, string) (T, error), resource string) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	item, err := find(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil "+resource)
	}
	return helper.Success(c, fiber.StatusOK, resource+" ditemukan", item)
}
