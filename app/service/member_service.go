package service

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
)

type MemberService struct {
	repo repository.MemberRepository
}

func NewMemberService(repo repository.MemberRepository) *MemberService {
	return &MemberService{repo: repo}
}

func (s *MemberService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	members, err := s.repo.FindAll(ctx)
	if err != nil {
		return translateError(c, err, "gagal mengambil data member")
	}

	return helper.Success(c, fiber.StatusOK, "daftar member berhasil diambil", members)
}

func (s *MemberService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	member, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil data member")
	}

	return helper.Success(c, fiber.StatusOK, "member ditemukan", member)
}

func (s *MemberService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if errs := ValidateCreateMember(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, MemberFromCreate(req))
	if err != nil {
		return translateError(c, err, "gagal menyimpan data member")
	}

	return helper.Created(c, "member berhasil dibuat", created,
		"/api/v1/members/"+created.ID)
}

func (s *MemberService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	var req model.ReplaceMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if errs := ValidateReplaceMember(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, MemberFromReplace(id, req))
	if err != nil {
		return translateError(c, err, "gagal memperbarui data member")
	}

	return helper.Success(c, fiber.StatusOK, "member berhasil diperbarui", result)
}

func (s *MemberService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, "gagal menghapus data member")
	}

	return helper.NoContent(c)
}
func (s *MemberService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}

	var req model.PatchMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if !req.Name.Present && !req.Email.Present && !req.Phone.Present && !req.Address.Present {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	var name, email string
	if req.Name.Present {
		if req.Name.Value != nil {
			name = strings.TrimSpace(*req.Name.Value)
		}
		req.Name.Value = &name
	}
	if req.Email.Present {
		if req.Email.Value != nil {
			email = normalizeEmail(*req.Email.Value)
		}
		req.Email.Value = &email
	}
	req.Phone.Value = normalizeOptional(req.Phone.Value)
	req.Address.Value = normalizeOptional(req.Address.Value)
	fields := validateMemberFields(name, email, req.Phone.Value)
	if !req.Name.Present {
		delete(fields, "name")
	}
	if !req.Email.Present {
		delete(fields, "email")
	}
	if len(fields) != 0 {
		return helper.FailValidation(c, fields)
	}

	member, err := s.repo.Patch(ctx, id, req)
	if err != nil {
		return translateError(c, err, "gagal memperbarui data member")
	}
	return helper.Success(c, fiber.StatusOK, "member berhasil diperbarui sebagian", member)
}
