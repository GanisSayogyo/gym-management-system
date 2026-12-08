package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
	"github.com/GanisSayogyo/gym-management-system/helper"
	"github.com/GanisSayogyo/gym-management-system/middleware"
)

// ErrInvalidCredentials sengaja satu pesan untuk username salah maupun
// password salah, supaya penyerang tidak bisa menebak username yang ada.
var ErrInvalidCredentials = errors.New("username atau password salah")

var (
	dummyHashOnce  sync.Once
	dummyHashValue string
)

// dummyHash dipakai untuk menyamakan waktu respons saat username tidak ada.
func dummyHash() string {
	dummyHashOnce.Do(func() {
		dummyHashValue, _ = helper.HashPassword("password-pura-pura-untuk-timing")
	})

	return dummyHashValue
}

type AuthService struct {
	users     repository.UserRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthService(users repository.UserRepository, jwtSecret string, tokenTTL time.Duration) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

// authenticate adalah logika inti login, terpisah dari Fiber supaya mudah dites.
func (s *AuthService) authenticate(ctx context.Context, req model.LoginRequest) (model.LoginResponse, error) {
	user, err := s.users.FindByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// Tetap jalankan bcrypt agar waktu respons mirip kasus password salah.
			helper.CheckPassword(dummyHash(), req.Password)

			return model.LoginResponse{}, ErrInvalidCredentials
		}

		return model.LoginResponse{}, err
	}

	if !helper.CheckPassword(user.PasswordHash, req.Password) {
		return model.LoginResponse{}, ErrInvalidCredentials
	}

	token, err := helper.GenerateToken(s.jwtSecret, user.ID, user.Role, s.tokenTTL)
	if err != nil {
		return model.LoginResponse{}, err
	}

	claims, err := helper.ParseToken(s.jwtSecret, token)
	if err != nil {
		return model.LoginResponse{}, err
	}

	return model.LoginResponse{
		Token:     token,
		ExpiresAt: claims.ExpiresAt.Time,
		User:      user,
	}, nil
}

func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	if errs := ValidateLogin(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.authenticate(ctx, req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return helper.Fail(c, fiber.StatusUnauthorized, err.Error())
		}

		return translateError(c, err, "gagal memproses login")
	}

	return helper.Success(c, fiber.StatusOK, "login berhasil", result)
}

func (s *AuthService) Me(c *fiber.Ctx) error {
	identity, ok := middleware.CurrentUser(c)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "token autentikasi diperlukan")
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	user, err := s.users.FindByID(ctx, identity.ID)
	if err != nil {
		return translateError(c, err, "gagal mengambil profil pengguna")
	}
	return helper.Success(c, fiber.StatusOK, "profil pengguna ditemukan", user)
}
