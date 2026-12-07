package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
)

type MembershipPlanService struct {
	repo repository.MembershipPlanRepository
}

func NewMembershipPlanService(repo repository.MembershipPlanRepository) *MembershipPlanService {
	return &MembershipPlanService{repo: repo}
}

func (s *MembershipPlanService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	plans, err := s.repo.FindAll(ctx)
	if err != nil {
		return translateError(c, err, "gagal mengambil data paket membership")
	}

	return helper.Success(c, fiber.StatusOK, "daftar paket membership berhasil diambil", plans)
}

func (s *MembershipPlanService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	plan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil data paket membership")
	}

	return helper.Success(c, fiber.StatusOK, "paket membership ditemukan", plan)
}

func (s *MembershipPlanService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateMembershipPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if errs := ValidateCreatePlan(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, PlanFromCreate(req))
	if err != nil {
		return translateError(c, err, "gagal menyimpan paket membership")
	}

	return helper.Created(c, "paket membership berhasil dibuat", created,
		"/api/v1/membership-plans/"+created.ID)
}

func (s *MembershipPlanService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	var req model.ReplaceMembershipPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if errs := ValidateReplacePlan(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, PlanFromReplace(id, req))
	if err != nil {
		return translateError(c, err, "gagal memperbarui paket membership")
	}

	return helper.Success(c, fiber.StatusOK, "paket membership berhasil diganti seluruhnya", result)
}

func (s *MembershipPlanService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	var req model.PatchMembershipPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if IsEmptyPlanPatch(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil data paket membership")
	}

	updated, errs := ApplyPlanPatch(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, "gagal memperbarui paket membership")
	}

	return helper.Success(c, fiber.StatusOK, "paket membership berhasil diperbarui sebagian", result)
}

func (s *MembershipPlanService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, "gagal menghapus paket membership")
	}

	return helper.NoContent(c)
}