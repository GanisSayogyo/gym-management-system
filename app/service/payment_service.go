package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

func (s *MembershipService) ListPayments(c *fiber.Ctx) error {
	membershipID := c.Query("membership_id")
	if membershipID == "" {
		return listResource(c, s.payments.FindAll, "pembayaran")
	}
	if !helper.IsUUID(membershipID) {
		return helper.FailValidation(c, map[string]string{"membership_id": "harus berupa UUID yang valid"})
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	payments := []model.Payment{}
	payment, err := s.payments.FindByMembershipID(ctx, membershipID)
	if err == nil {
		payments = append(payments, payment)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return translateError(c, err, "gagal mengambil pembayaran")
	}
	return helper.Success(c, fiber.StatusOK, "daftar pembayaran berhasil diambil", payments)
}

func (s *MembershipService) GetPayment(c *fiber.Ctx) error {
	return getResource(c, s.payments.FindByID, "pembayaran")
}

func (s *MembershipService) CreatePayment(c *fiber.Ctx) error {
	var req model.CreatePaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.PaymentMethod = strings.TrimSpace(req.PaymentMethod)
	if req.Status == "" {
		req.Status = "pending"
	}
	fields := map[string]string{}
	if !helper.IsUUID(req.MembershipID) {
		fields["membership_id"] = "harus berupa UUID yang valid"
	}
	if req.Amount <= 0 {
		fields["amount"] = "harus lebih dari nol"
	}
	if length := utf8.RuneCountInString(req.PaymentMethod); length == 0 || length > 30 {
		fields["payment_method"] = "wajib diisi dan maksimal 30 karakter"
	}
	if !validPaymentStatus(req.Status) {
		fields["status"] = "pilih pending, paid, atau failed"
	}
	if len(fields) != 0 {
		return helper.FailValidation(c, fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var created model.Payment
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if err := repository.LockMembership(ctx, tx, req.MembershipID); err != nil {
			return referenceError(err, "membership tidak ditemukan")
		}
		memberships := repository.NewMembershipRepository(tx)
		membership, err := memberships.FindByID(ctx, req.MembershipID)
		if err != nil {
			return err
		}
		if membership.Status == "cancelled" || membership.Status == "expired" {
			return fiber.NewError(fiber.StatusConflict, "membership tidak bisa dibayar pada status ini")
		}
		plan, err := repository.NewMembershipPlanRepository(tx).FindByID(ctx, membership.PlanID)
		if err != nil {
			return err
		}
		if req.Amount != plan.Price {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "nominal harus sama dengan harga penuh paket")
		}
		payment := model.Payment{
			MembershipID: req.MembershipID, Amount: req.Amount, PaymentMethod: req.PaymentMethod, Status: req.Status,
		}
		if req.Status == "paid" {
			now := time.Now()
			payment.PaidAt = &now
		}
		created, err = repository.NewPaymentRepository(tx).Create(ctx, payment)
		if err != nil {
			return err
		}
		return s.activatePaidMembership(ctx, memberships, membership, created.Status)
	})
	if err != nil {
		return translateError(c, err, "gagal mencatat pembayaran")
	}
	return helper.Created(c, "pembayaran berhasil dicatat", created, "/api/v1/payments/"+created.ID)
}

func (s *MembershipService) ChangePaymentStatus(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	var req model.StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if !validPaymentStatus(req.Status) {
		return helper.FailValidation(c, map[string]string{"status": "pilih pending, paid, atau failed"})
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var updated model.Payment
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		payments := repository.NewPaymentRepository(tx)
		payment, err := payments.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if err := repository.LockMembership(ctx, tx, payment.MembershipID); err != nil {
			return err
		}
		payment, err = payments.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if payment.Status == req.Status {
			updated = payment
			return nil
		}
		if payment.Status == "paid" {
			return fiber.NewError(fiber.StatusConflict, "pembayaran yang sudah berhasil tidak bisa dikembalikan statusnya")
		}

		memberships := repository.NewMembershipRepository(tx)
		membership, err := memberships.FindByID(ctx, payment.MembershipID)
		if err != nil {
			return err
		}
		if membership.Status == "cancelled" || membership.Status == "expired" {
			return fiber.NewError(fiber.StatusConflict, "pembayaran tidak bisa diubah pada status membership ini")
		}
		payment.Status = req.Status
		if req.Status == "paid" {
			now := time.Now()
			payment.PaidAt = &now
		}
		updated, err = payments.Update(ctx, payment)
		if err != nil {
			return err
		}
		return s.activatePaidMembership(ctx, memberships, membership, updated.Status)
	})
	if err != nil {
		return translateError(c, err, "gagal memperbarui status pembayaran")
	}
	return helper.Success(c, fiber.StatusOK, "status pembayaran diperbarui", updated)
}

func validPaymentStatus(status string) bool {
	return status == "pending" || status == "paid" || status == "failed"
}

func (s *MembershipService) activatePaidMembership(ctx context.Context, memberships repository.MembershipRepository, membership model.Membership, paymentStatus string) error {
	if paymentStatus != "paid" {
		return nil
	}
	if err := validateMembershipTransition(membership, "active", gymDate(time.Now(), s.location)); err != nil {
		return err
	}
	if membership.Status == "active" {
		return nil
	}
	membership.Status = "active"
	_, err := memberships.Update(ctx, membership)
	return err
}
