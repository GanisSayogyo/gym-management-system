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

	Auth        *service.AuthService
	Plans       *service.MembershipPlanService
	Members     *service.MemberService
	Memberships *service.MembershipService
	Trainers    *service.TrainerService
	Schedules   *service.TrainingScheduleService
	Attendances *service.AttendanceService
}

func Register(app *fiber.App, pool *pgxpool.Pool, deps Dependencies) {
	api := app.Group("/api/v1")
	authenticate := middleware.RequireAuth(deps.JWTSecret)
	requireAdmin := middleware.RequireRole(middleware.RoleAdmin)
	requireStaff := middleware.RequireRole(middleware.RoleAdmin, middleware.RoleTrainer)

	api.Get("/health", healthCheck(pool))
	api.Post("/auth/login", middleware.RequireJSON, deps.Auth.Login)
	api.Get("/auth/me", authenticate, requireStaff, deps.Auth.Me)

	plans := api.Group("/membership-plans", authenticate, requireAdmin, middleware.RequireJSON)
	plans.Get("/", deps.Plans.List)
	plans.Get("/:id", deps.Plans.Get)
	plans.Post("/", deps.Plans.Create)
	plans.Put("/:id", deps.Plans.Replace)
	plans.Patch("/:id", deps.Plans.Patch)
	plans.Delete("/:id", deps.Plans.Delete)

	members := api.Group("/members", authenticate, requireAdmin, middleware.RequireJSON)
	members.Get("/", deps.Members.List)
	members.Get("/:id", deps.Members.Get)
	members.Post("/", deps.Members.Create)
	members.Put("/:id", deps.Members.Replace)
	members.Patch("/:id", deps.Members.Patch)
	members.Delete("/:id", deps.Members.Delete)

	memberships := api.Group("/memberships", authenticate, requireAdmin, middleware.RequireJSON)
	memberships.Get("/", deps.Memberships.List)
	memberships.Get("/:id", deps.Memberships.Get)
	memberships.Post("/", deps.Memberships.Create)
	memberships.Patch("/:id/status", deps.Memberships.ChangeStatus)

	payments := api.Group("/payments", authenticate, requireAdmin, middleware.RequireJSON)
	payments.Get("/", deps.Memberships.ListPayments)
	payments.Get("/:id", deps.Memberships.GetPayment)
	payments.Post("/", deps.Memberships.CreatePayment)
	payments.Patch("/:id/status", deps.Memberships.ChangePaymentStatus)

	trainers := api.Group("/trainers", authenticate, requireStaff)
	trainers.Get("/", deps.Trainers.List)
	trainers.Get("/:id", deps.Trainers.Get)
	trainers.Post("/", requireAdmin, middleware.RequireJSON, deps.Trainers.Create)
	trainers.Put("/:id", requireAdmin, middleware.RequireJSON, deps.Trainers.Replace)
	trainers.Delete("/:id", requireAdmin, deps.Trainers.Delete)

	schedules := api.Group("/training-schedules", authenticate, requireStaff)
	schedules.Get("/", deps.Schedules.List)
	schedules.Get("/:id", deps.Schedules.Get)
	schedules.Post("/", requireAdmin, middleware.RequireJSON, deps.Schedules.Create)
	schedules.Put("/:id", requireAdmin, middleware.RequireJSON, deps.Schedules.Replace)
	schedules.Patch("/:id/status", middleware.RequireJSON, deps.Schedules.ChangeStatus)
	schedules.Delete("/:id", requireAdmin, deps.Schedules.Delete)

	attendances := api.Group("/attendances", authenticate, requireAdmin)
	attendances.Get("/", deps.Attendances.List)
	attendances.Get("/:id", deps.Attendances.Get)
	attendances.Post("/check-in", middleware.RequireJSON, deps.Attendances.CheckIn)
	attendances.Patch("/:id/check-out", deps.Attendances.CheckOut)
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
