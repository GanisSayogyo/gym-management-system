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

type Dependencies struct {
	JWTSecret string

	Auth    *service.AuthService
	Plans   *service.MembershipPlanService
	Members *service.MemberService
}

func Register(app *fiber.App, pool *pgxpool.Pool, deps Dependencies) {
	api := app.Group("/api/v1")

	api.Get("/health", healthCheck(pool))
	api.Post("/auth/login", middleware.RequireJSON, deps.Auth.Login)

	adminOnly := []fiber.Handler{
		middleware.RequireAuth(deps.JWTSecret),
		middleware.RequireRole(middleware.RoleAdmin),
		middleware.RequireJSON,
	}

	plans := api.Group("/membership-plans", adminOnly...)
	plans.Get("/", deps.Plans.List)
	plans.Get("/:id", deps.Plans.Get)
	plans.Post("/", deps.Plans.Create)
	plans.Put("/:id", deps.Plans.Replace)
	plans.Patch("/:id", deps.Plans.Patch)
	plans.Delete("/:id", deps.Plans.Delete)

	members := api.Group("/members", adminOnly...)
	members.Get("/", deps.Members.List)
	members.Get("/:id", deps.Members.Get)
	members.Post("/", deps.Members.Create)
	members.Put("/:id", deps.Members.Replace)
	members.Delete("/:id", deps.Members.Delete)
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