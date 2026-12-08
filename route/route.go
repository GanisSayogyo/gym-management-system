package route

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GanisSayogyo/gym-management-system/app/service"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/middleware"
)

func Register(app *fiber.App, pool *pgxpool.Pool, planService *service.MembershipPlanService, memberService *service.MemberService) {
	api := app.Group("/api/v1")

	api.Get("/health", healthCheck(pool))

	plans := api.Group("/membership-plans", middleware.RequireJSON)
	plans.Get("/", planService.List)
	plans.Get("/:id", planService.Get)
	plans.Post("/", planService.Create)
	plans.Put("/:id", planService.Replace)
	plans.Patch("/:id", planService.Patch)
	plans.Delete("/:id", planService.Delete)
	members := api.Group("/members", middleware.RequireJSON)
	members.Get("/", memberService.List)
	members.Get("/:id", memberService.Get)
	members.Post("/", memberService.Create)
	members.Put("/:id", memberService.Replace)
	members.Delete("/:id", memberService.Delete)
}

func healthCheck(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			return helper.Fail(c, fiber.StatusServiceUnavailable,
				"database tidak dapat dihubungi")
		}

		return helper.Success(c, fiber.StatusOK, "server dan database berjalan", nil)
	}
}
