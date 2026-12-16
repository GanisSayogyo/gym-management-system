package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/GanisSayogyo/gym-management-system/app/repository"
)

func TestMapRepositoryError(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantKnown  bool
	}{
		{"not found", repository.ErrNotFound, fiber.StatusNotFound, true},
		{
			"not found terbungkus",
			fmt.Errorf("find membership plan by id: %w", repository.ErrNotFound),
			fiber.StatusNotFound, true,
		},
		{"duplicate", repository.ErrDuplicate, fiber.StatusConflict, true},
		{
			"foreign key (hapus data yang masih dipakai)",
			fmt.Errorf("%w: %w", repository.ErrForeignKeyViolation, errors.New("pg 23503")),
			fiber.StatusConflict, true,
		},
		{
			"id tidak valid",
			fmt.Errorf("%w: expected hyphens", repository.ErrInvalidID),
			fiber.StatusBadRequest, true,
		},
		{
			"check violation",
			fmt.Errorf("%w: %w", repository.ErrCheckViolation, errors.New("pg 23514")),
			fiber.StatusUnprocessableEntity, true,
		},
		{"error tidak dikenal", errors.New("koneksi putus"), 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, message, known := mapRepositoryError(tc.err)

			if known != tc.wantKnown {
				t.Fatalf("known: harap %v, dapat %v", tc.wantKnown, known)
			}
			if status != tc.wantStatus {
				t.Errorf("status: harap %d, dapat %d", tc.wantStatus, status)
			}
			if known && message == "" {
				t.Error("error yang dikenal seharusnya punya pesan")
			}
		})
	}
}

func TestTranslateErrorResponse(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string // kosong berarti tidak diperiksa
	}{
		{
			"foreign key menjadi 409",
			fmt.Errorf("%w: pg 23503", repository.ErrForeignKeyViolation),
			fiber.StatusConflict, "",
		},
		{
			"error tak dikenal menjadi 500 dengan pesan umum",
			errors.New("koneksi putus"),
			fiber.StatusInternalServerError, "gagal menghapus data",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c *fiber.Ctx) error {
				return translateError(c, tc.err, "gagal menghapus data")
			})

			resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status: harap %d, dapat %d", tc.wantStatus, resp.StatusCode)
			}

			var body model.WebResponse
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("body bukan JSON yang valid: %v", err)
			}
			if body.Success {
				t.Error("success seharusnya false")
			}
			if tc.wantMessage != "" && body.Message != tc.wantMessage {
				t.Errorf("message: harap %q, dapat %q", tc.wantMessage, body.Message)
			}
		})
	}
}