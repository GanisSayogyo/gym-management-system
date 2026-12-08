package middleware

import (
	"slices"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/helper"
)

const (
	RoleAdmin   = "admin"
	RoleTrainer = "trainer"
)

func RequireRole(allowed ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := CurrentUser(c)
		if !ok {
			return unauthorized(c, "token autentikasi diperlukan")
		}

		if !slices.Contains(allowed, user.Role) {
			return helper.Fail(c, fiber.StatusForbidden,
				"anda tidak berhak mengakses sumber daya ini")
		}

		return c.Next()
	}
}