package service

import (
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/gofiber/fiber/v2"
)

type AttendanceService struct {
	attendances repository.AttendanceRepository
	members     repository.MemberRepository
	memberships repository.MembershipRepository
	location    *time.Location
}

func NewAttendanceService(
	attendances repository.AttendanceRepository,
	members repository.MemberRepository,
	memberships repository.MembershipRepository,
	location *time.Location,
) *AttendanceService {
	return &AttendanceService{attendances: attendances, members: members, memberships: memberships, location: location}
}

func (s *AttendanceService) List(c *fiber.Ctx) error {
	memberID := c.Query("member_id")
	if memberID == "" {
		return listResource(c, s.attendances.FindAll, "kehadiran")
	}
	if !helper.IsUUID(memberID) {
		return helper.FailValidation(c, map[string]string{"member_id": "harus berupa UUID yang valid"})
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	items, err := s.attendances.FindByMemberID(ctx, memberID)
	if err != nil {
		return translateError(c, err, "gagal mengambil riwayat kehadiran")
	}
	return helper.Success(c, fiber.StatusOK, "riwayat kehadiran ditemukan", items)
}

func (s *AttendanceService) Get(c *fiber.Ctx) error {
	return getResource(c, s.attendances.FindByID, "kehadiran")
}

func (s *AttendanceService) CheckIn(c *fiber.Ctx) error {
	var req model.CheckInRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if !helper.IsUUID(req.MemberID) {
		return helper.FailValidation(c, map[string]string{"member_id": "harus berupa UUID yang valid"})
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	if _, err := s.members.FindByID(ctx, req.MemberID); err != nil {
		return translateError(c, err, "gagal memeriksa member")
	}
	now := time.Now()
	active, err := s.memberships.HasActiveMembership(ctx, req.MemberID, now.In(s.location), true)
	if err != nil {
		return translateError(c, err, "gagal memeriksa membership")
	}
	if !active {
		return helper.Fail(c, fiber.StatusConflict, "member tidak memiliki membership aktif pada tanggal check-in")
	}
	entry, err := s.attendances.Create(ctx, model.Attendance{MemberID: req.MemberID, CheckIn: now})
	if err != nil {
		return translateError(c, err, "gagal mencatat check-in")
	}
	return helper.Created(c, "check-in berhasil dicatat", entry, "/api/v1/attendances/"+entry.ID)
}

func (s *AttendanceService) CheckOut(c *fiber.Ctx) error {
	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa UUID yang valid")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	entry, err := s.attendances.CheckOut(ctx, id, time.Now())
	if err != nil {
		return translateError(c, err, "gagal mencatat check-out")
	}
	return helper.Success(c, fiber.StatusOK, "check-out berhasil dicatat", entry)
}
