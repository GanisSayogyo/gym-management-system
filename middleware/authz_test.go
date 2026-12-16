package middleware

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/helper"
)

func newRoleTestApp() *fiber.App {
	app := fiber.New()

	ok := func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) }

	app.Get("/admin-only", RequireAuth(testSecret), RequireRole(RoleAdmin), ok)

	app.Get("/staff", RequireAuth(testSecret), RequireRole(RoleAdmin, RoleTrainer), ok)

	app.Get("/misconfigured", RequireRole(RoleAdmin), ok)

	return app
}

func tokenFor(t *testing.T, role string) string {
	t.Helper()

	token, err := helper.GenerateToken(testSecret, "u-1", role, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func doRoleRequest(t *testing.T, path, token string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		t.Fatal(err)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := newRoleTestApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}

	return resp
}

func TestRequireRoleAllowsListedRoles(t *testing.T) {
	tests := []struct {
		name string
		path string
		role string
	}{
		{"admin ke rute admin", "/admin-only", RoleAdmin},
		{"admin ke rute staff", "/staff", RoleAdmin},
		{"trainer ke rute staff", "/staff", RoleTrainer},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRoleRequest(t, tt.path, tokenFor(t, tt.role))
			defer resp.Body.Close()

			if resp.StatusCode != fiber.StatusOK {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
		})
	}
}

func TestRequireRoleForbidsOtherRole(t *testing.T) {
	resp := doRoleRequest(t, "/admin-only", tokenFor(t, RoleTrainer))
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}

	var body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("body bukan JSON yang valid: %v", err)
	}

	if body.Success || body.Message == "" {
		t.Errorf("body 403 tidak sesuai format standar: %+v", body)
	}
}

func TestRequireRoleUnknownRoleIsForbidden(t *testing.T) {
	resp := doRoleRequest(t, "/staff", tokenFor(t, "superuser"))
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("role di luar daftar: status = %d, want 403", resp.StatusCode)
	}
}

func TestRequireRoleWithoutTokenIs401Not403(t *testing.T) {
	resp := doRoleRequest(t, "/admin-only", "")
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("tanpa token: status = %d, want 401", resp.StatusCode)
	}
}

func TestRequireRoleWithoutRequireAuthFailsClosed(t *testing.T) {
	resp := doRoleRequest(t, "/misconfigured", tokenFor(t, RoleAdmin))
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("urutan middleware salah: status = %d, want 401", resp.StatusCode)
	}
}