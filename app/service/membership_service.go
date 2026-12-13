package service

import (
	"context"
	"errors"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MembershipService struct {
	pool        *pgxpool.Pool
	location    *time.Location
	members     repository.MemberRepository
	plans       repository.MembershipPlanRepository
	memberships repository.MembershipRepository
	payments    repository.PaymentRepository
}

func NewMembershipService(pool *pgxpool.Pool, location *time.Location) *MembershipService {
	return &MembershipService{
		pool: pool, location: location,
		members: repository.NewMemberRepository(pool), plans: repository.NewMembershipPlanRepository(pool),
		memberships: repository.NewMembershipRepository(pool), payments: repository.NewPaymentRepository(pool),
	}
}

func (s *MembershipService) List(c *fiber.Ctx) error {
	memberID := c.Query("member_id")
	if memberID != "" && !helper.IsUUID(memberID) {
		return helper.FailValidation(c, map[string]string{"member_id": "harus berupa UUID yang valid"})
	}
	find := s.memberships.FindAll
	if memberID != "" {
		find = func(ctx context.Context) ([]model.Membership, error) {
			return s.memberships.FindByMemberID(ctx, memberID)
		}
	}

	return listResource(c, func(ctx context.Context) ([]model.Membership, error) {
		items, err := find(ctx)
		today := gymDate(time.Now(), s.location)
		for i := range items {
			items[i].Status = membershipStatusAsOf(items[i], today)
		}
		return items, err
	}, "membership")
}

func (s *MembershipService) Get(c *fiber.Ctx) error {
	return getResource(c, func(ctx context.Context, id string) (model.Membership, error) {
		item, err := s.memberships.FindByID(ctx, id)
		if err != nil {
			return model.Membership{}, err
		}
		item.Status = membershipStatusAsOf(item, gymDate(time.Now(), s.location))
		return item, nil
	}, "membership")
}

func (s *MembershipService) Create(c *fiber.Ctx) error {
	var req model.CreateMembershipRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	fields := map[string]string{}
	if !helper.IsUUID(req.MemberID) {
		fields["member_id"] = "harus berupa UUID yang valid"
	}
	if !helper.IsUUID(req.PlanID) {
		fields["plan_id"] = "harus berupa UUID yang valid"
	}
	start := gymDate(time.Now(), s.location)
	if req.StartDate != "" {
		var err error
		start, err = time.ParseInLocation(time.DateOnly, req.StartDate, s.location)
		if err != nil {
			fields["start_date"] = "gunakan format YYYY-MM-DD"
		}
	}
	if len(fields) != 0 {
		return helper.FailValidation(c, fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	if _, err := s.members.FindByID(ctx, req.MemberID); err != nil {
		return translateError(c, referenceError(err, "member tidak ditemukan"), "gagal memeriksa member")
	}
	plan, err := s.plans.FindByID(ctx, req.PlanID)
	if err != nil {
		return translateError(c, referenceError(err, "paket membership tidak ditemukan"), "gagal memeriksa paket membership")
	}
	if !plan.IsActive {
		return helper.Fail(c, fiber.StatusUnprocessableEntity, "paket membership tidak aktif")
	}

	created, err := s.memberships.Create(ctx, model.Membership{
		MemberID: req.MemberID, PlanID: req.PlanID, StartDate: start,
		EndDate: start.AddDate(0, 0, plan.DurationDays-1), Status: "pending",
	})
	if err != nil {
		return translateError(c, err, "gagal membuat membership")
	}
	return helper.Created(c, "membership berhasil dibuat", created, "/api/v1/memberships/"+created.ID)
}

func (s *MembershipService) ChangeStatus(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	var req model.StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	switch req.Status {
	case "pending", "active", "expired", "cancelled":
	default:
		return helper.FailValidation(c, map[string]string{"status": "pilih pending, active, expired, atau cancelled"})
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var updated model.Membership
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if err := repository.LockMembership(ctx, tx, id); err != nil {
			return err
		}
		memberships := repository.NewMembershipRepository(tx)
		current, err := memberships.FindByID(ctx, id)
		if err != nil {
			return err
		}
		today := gymDate(time.Now(), s.location)
		if err := validateMembershipTransition(current, req.Status, today); err != nil {
			return err
		}
		if current.Status == req.Status {
			updated = current
			return nil
		}
		if req.Status == "active" {
			payment, err := repository.NewPaymentRepository(tx).FindByMembershipID(ctx, id)
			if errors.Is(err, repository.ErrNotFound) || (err == nil && payment.Status != "paid") {
				return fiber.NewError(fiber.StatusConflict, "membership harus dibayar sebelum diaktifkan")
			}
			if err != nil {
				return err
			}
		}

		current.Status = req.Status
		updated, err = memberships.Update(ctx, current)
		return err
	})
	if err != nil {
		return translateError(c, err, "gagal memperbarui status membership")
	}
	return helper.Success(c, fiber.StatusOK, "status membership diperbarui", updated)
}

func gymDate(t time.Time, location *time.Location) time.Time {
	year, month, day := t.In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location)
}

func membershipPeriodEnded(membership model.Membership, today time.Time) bool {
	year, month, day := membership.EndDate.Date()
	end := time.Date(year, month, day, 0, 0, 0, 0, today.Location())
	return today.After(end)
}

func membershipStatusAsOf(membership model.Membership, today time.Time) string {
	if membership.Status == "active" && membershipPeriodEnded(membership, today) {
		return "expired"
	}
	return membership.Status
}

func validateMembershipTransition(current model.Membership, target string, today time.Time) error {
	effectiveStatus := membershipStatusAsOf(current, today)
	if target == effectiveStatus {
		return nil
	}
	valid := false
	switch target {
	case "active":
		valid = effectiveStatus == "pending" && !membershipPeriodEnded(current, today)
	case "expired":
		valid = effectiveStatus == "pending" && membershipPeriodEnded(current, today)
	case "cancelled":
		valid = effectiveStatus == "active" || effectiveStatus == "pending"
	}
	if !valid {
		return fiber.NewError(fiber.StatusConflict, "perubahan status membership tidak diizinkan")
	}
	return nil
}
