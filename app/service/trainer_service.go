package service

import (
	"strings"
	"unicode/utf8"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/middleware"
	"github.com/gofiber/fiber/v2"
)

type TrainerService struct {
	trainers repository.TrainerRepository
	users    repository.UserRepository
}

func NewTrainerService(trainers repository.TrainerRepository, users repository.UserRepository) *TrainerService {
	return &TrainerService{trainers: trainers, users: users}
}

func (s *TrainerService) List(c *fiber.Ctx) error {
	actor, _ := middleware.CurrentUser(c)
	if actor.Role == middleware.RoleAdmin {
		return listResource(c, s.trainers.FindAll, "trainer")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	profile, err := s.trainers.FindByUserID(ctx, actor.ID)
	if err != nil {
		return translateError(c, err, "gagal mengambil profil trainer")
	}
	return helper.Success(c, fiber.StatusOK, "profil trainer ditemukan", []model.Trainer{profile})
}

func (s *TrainerService) Get(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	actor, _ := middleware.CurrentUser(c)
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	profile, err := s.trainers.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil profil trainer")
	}
	if actor.Role != middleware.RoleAdmin && actor.ID != profile.UserID {
		return helper.Fail(c, fiber.StatusForbidden, "anda tidak berhak mengakses profil trainer ini")
	}
	return helper.Success(c, fiber.StatusOK, "profil trainer ditemukan", profile)
}

func (s *TrainerService) Create(c *fiber.Ctx) error {
	return s.save(c, "")
}

func (s *TrainerService) Replace(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	return s.save(c, id)
}

func (s *TrainerService) save(c *fiber.Ctx, id string) error {
	var req model.TrainerRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if fields := validateTrainer(req); len(fields) != 0 {
		return helper.FailValidation(c, fields)
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	user, err := s.users.FindByID(ctx, req.UserID)
	if err != nil {
		return translateError(c, referenceError(err, "akun trainer tidak ditemukan"), "gagal memeriksa akun trainer")
	}
	if user.Role != middleware.RoleTrainer {
		return helper.Fail(c, fiber.StatusUnprocessableEntity, "akun harus memiliki role trainer")
	}

	profile := model.Trainer{
		ID: id, UserID: req.UserID, Specialization: normalizeOptional(req.Specialization), Phone: normalizeOptional(req.Phone),
	}
	if id == "" {
		created, err := s.trainers.Create(ctx, profile)
		if err != nil {
			return translateError(c, err, "gagal membuat trainer")
		}
		return helper.Created(c, "trainer berhasil dibuat", created, "/api/v1/trainers/"+created.ID)
	}

	updated, err := s.trainers.Update(ctx, profile)
	if err != nil {
		return translateError(c, err, "gagal memperbarui trainer")
	}
	return helper.Success(c, fiber.StatusOK, "trainer berhasil diperbarui", updated)
}

func (s *TrainerService) Delete(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	if err := s.trainers.Delete(ctx, id); err != nil {
		return translateError(c, err, "gagal menghapus trainer")
	}
	return helper.NoContent(c)
}

func validateTrainer(req model.TrainerRequest) map[string]string {
	fields := map[string]string{}
	if !helper.IsUUID(req.UserID) {
		fields["user_id"] = "harus berupa UUID yang valid"
	}
	if req.Specialization != nil && utf8.RuneCountInString(strings.TrimSpace(*req.Specialization)) > 100 {
		fields["specialization"] = "maksimal 100 karakter"
	}
	if phone := normalizeOptional(req.Phone); phone != nil {
		if message := validatePhone(*phone); message != "" {
			fields["phone"] = message
		}
	}
	return fields
}
