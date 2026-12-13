package service

import (
	"context"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TrainingScheduleService struct {
	pool      *pgxpool.Pool
	members   repository.MemberRepository
	trainers  repository.TrainerRepository
	schedules repository.TrainingScheduleRepository
}

func NewTrainingScheduleService(pool *pgxpool.Pool) *TrainingScheduleService {
	return &TrainingScheduleService{
		pool: pool, members: repository.NewMemberRepository(pool),
		trainers: repository.NewTrainerRepository(pool), schedules: repository.NewTrainingScheduleRepository(pool),
	}
}

func (s *TrainingScheduleService) List(c *fiber.Ctx) error {
	actor, _ := middleware.CurrentUser(c)
	if actor.Role == middleware.RoleAdmin {
		return listResource(c, s.schedules.FindAll, "jadwal latihan")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	profile, err := s.trainers.FindByUserID(ctx, actor.ID)
	if err != nil {
		return translateError(c, err, "gagal mengambil profil trainer")
	}
	schedules, err := s.schedules.FindByTrainerID(ctx, profile.ID)
	if err != nil {
		return translateError(c, err, "gagal mengambil jadwal latihan")
	}
	return helper.Success(c, fiber.StatusOK, "daftar jadwal latihan berhasil diambil", schedules)
}

func (s *TrainingScheduleService) Get(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	actor, _ := middleware.CurrentUser(c)
	schedule, err := s.schedules.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "gagal mengambil jadwal latihan")
	}
	if err := requireScheduleOwner(ctx, s.trainers, actor, schedule.TrainerID); err != nil {
		return translateError(c, err, "gagal memeriksa hak akses jadwal")
	}
	member, err := s.members.FindByID(ctx, schedule.MemberID)
	if err != nil {
		return translateError(c, err, "gagal mengambil ringkasan member")
	}
	detail := model.TrainingScheduleDetail{
		TrainingSchedule: schedule, Member: model.TrainingMember{ID: member.ID, Name: member.Name},
	}
	return helper.Success(c, fiber.StatusOK, "jadwal latihan ditemukan", detail)
}

func (s *TrainingScheduleService) Create(c *fiber.Ctx) error {
	return s.save(c, "")
}

func (s *TrainingScheduleService) Replace(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	return s.save(c, id)
}

func (s *TrainingScheduleService) save(c *fiber.Ctx, id string) error {
	var req model.TrainingScheduleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if fields := validateSchedule(req); len(fields) != 0 {
		return helper.FailValidation(c, fields)
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	if _, err := s.members.FindByID(ctx, req.MemberID); err != nil {
		return translateError(c, referenceError(err, "member tidak ditemukan"), "gagal memeriksa member")
	}

	schedule := model.TrainingSchedule{
		ID: id, MemberID: req.MemberID, TrainerID: req.TrainerID,
		StartAt: req.StartAt, EndAt: req.EndAt, Notes: normalizeOptional(req.Notes), Status: "scheduled",
	}
	var saved model.TrainingSchedule
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		schedules := repository.NewTrainingScheduleRepository(tx)
		var excludeID *string
		if id != "" {
			if err := repository.LockTrainingSchedule(ctx, tx, id); err != nil {
				return err
			}
			current, err := schedules.FindByID(ctx, id)
			if err != nil {
				return err
			}
			if current.Status != "scheduled" {
				return fiber.NewError(fiber.StatusConflict, "hanya jadwal berstatus scheduled yang dapat dijadwalkan ulang")
			}
			schedule.Status = current.Status
			excludeID = &id
		}

		if err := repository.LockTrainerForScheduling(ctx, tx, schedule.TrainerID); err != nil {
			return referenceError(err, "trainer tidak ditemukan")
		}
		if err := checkTrainerScheduleConflict(ctx, schedules, schedule, excludeID); err != nil {
			return err
		}

		var err error
		if id == "" {
			saved, err = schedules.Create(ctx, schedule)
		} else {
			saved, err = schedules.Update(ctx, schedule)
		}
		return err
	})
	if err != nil {
		return translateError(c, err, "gagal menyimpan jadwal latihan")
	}
	if id == "" {
		return helper.Created(c, "jadwal latihan berhasil dibuat", saved, "/api/v1/training-schedules/"+saved.ID)
	}
	return helper.Success(c, fiber.StatusOK, "jadwal latihan berhasil diperbarui", saved)
}

func (s *TrainingScheduleService) ChangeStatus(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	var req model.StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	switch req.Status {
	case "scheduled", "completed", "cancelled":
	default:
		return helper.FailValidation(c, map[string]string{"status": "pilih scheduled, completed, atau cancelled"})
	}

	actor, _ := middleware.CurrentUser(c)
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var updated model.TrainingSchedule
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if err := repository.LockTrainingSchedule(ctx, tx, id); err != nil {
			return err
		}
		schedules := repository.NewTrainingScheduleRepository(tx)
		current, err := schedules.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if err := repository.LockTrainerForScheduling(ctx, tx, current.TrainerID); err != nil {
			return err
		}
		if err := requireScheduleOwner(ctx, repository.NewTrainerRepository(tx), actor, current.TrainerID); err != nil {
			return err
		}
		if actor.Role != middleware.RoleAdmin && req.Status != "completed" {
			return fiber.NewError(fiber.StatusForbidden, "trainer hanya dapat menandai sesi sendiri sebagai selesai")
		}
		if current.Status == req.Status {
			updated = current
			return nil
		}
		if current.Status != "scheduled" {
			return fiber.NewError(fiber.StatusConflict, "jadwal yang sudah selesai atau dibatalkan tidak dapat diubah")
		}
		current.Status = req.Status
		if req.Status == "completed" {
			if err := checkTrainerScheduleConflict(ctx, schedules, current, &id); err != nil {
				return err
			}
		}
		updated, err = schedules.Update(ctx, current)
		return err
	})
	if err != nil {
		return translateError(c, err, "gagal memperbarui status jadwal latihan")
	}
	return helper.Success(c, fiber.StatusOK, "status jadwal latihan diperbarui", updated)
}

func (s *TrainingScheduleService) Delete(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	if err := s.schedules.Delete(ctx, id); err != nil {
		return translateError(c, err, "gagal menghapus jadwal latihan")
	}
	return helper.NoContent(c)
}

func requireScheduleOwner(ctx context.Context, trainers repository.TrainerRepository, actor middleware.AuthUser, trainerID string) error {
	if actor.Role == middleware.RoleAdmin {
		return nil
	}
	profile, err := trainers.FindByID(ctx, trainerID)
	if err != nil {
		return err
	}
	if actor.Role != middleware.RoleTrainer || actor.ID != profile.UserID {
		return fiber.NewError(fiber.StatusForbidden, "anda tidak berhak mengakses jadwal trainer lain")
	}
	return nil
}

func checkTrainerScheduleConflict(ctx context.Context, schedules repository.TrainingScheduleRepository, schedule model.TrainingSchedule, excludeID *string) error {
	conflict, err := schedules.HasTrainerScheduleConflict(ctx, schedule.TrainerID, schedule.StartAt, schedule.EndAt, []string{"scheduled", "completed"}, excludeID)
	if err != nil {
		return err
	}
	if conflict {
		return fiber.NewError(fiber.StatusConflict, "jadwal trainer bertabrakan dengan sesi lain")
	}
	return nil
}

func validateSchedule(req model.TrainingScheduleRequest) map[string]string {
	fields := map[string]string{}
	if !helper.IsUUID(req.MemberID) {
		fields["member_id"] = "harus berupa UUID yang valid"
	}
	if !helper.IsUUID(req.TrainerID) {
		fields["trainer_id"] = "harus berupa UUID yang valid"
	}
	if req.StartAt.IsZero() {
		fields["start_at"] = "wajib diisi"
	}
	if !req.EndAt.After(req.StartAt) {
		fields["end_at"] = "harus setelah start_at"
	}
	return fields
}
