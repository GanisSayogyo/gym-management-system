package middleware

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/GanisSayogyo/gym-management-system/helper"
)

const testSecret = "secret-tes-middleware-minimal-32-karakter!"

func newAuthTestApp() *fiber.App {
	app := fiber.New()

	app.Get("/protected", RequireAuth(testSecret), func(c *fiber.Ctx) error {
		user, ok := CurrentUser(c)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		return c.JSON(fiber.Map{"id": user.ID, "role": user.Role})
	})

	return app
}

func doProtected(t *testing.T, authorization string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, "/protected", nil)
	if err != nil {
		t.Fatal(err)
	}

	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	resp, err := newAuthTestApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}

	return resp
}

func TestRequireAuthRejectsWithoutValidToken(t *testing.T) {
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, helper.Claims{
		UserID: "u-1",
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	otherSecretToken, _ := helper.GenerateToken("secret-lain-yang-juga-32-karakter!!!!", "u-1", "admin", time.Hour)

	tests := []struct {
		name          string
		authorization string
	}{
		{"tanpa header", ""},
		{"skema bukan Bearer", "Basic abc123"},
		{"Bearer tanpa token", "Bearer "},
		{"token sampah", "Bearer bukan.token.jwt"},
		{"token kedaluwarsa", "Bearer " + expired},
		{"token ditandatangani secret lain", "Bearer " + otherSecretToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doProtected(t, tt.authorization)

			if resp.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", resp.StatusCode)
			}

			if resp.Header.Get("WWW-Authenticate") != "Bearer" {
				t.Error("header WWW-Authenticate: Bearer seharusnya ada pada respons 401")
			}
		})
	}
}

func TestRequireAuthAcceptsValidToken(t *testing.T) {
	token, err := helper.GenerateToken(testSecret, "u-42", "trainer", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	for _, scheme := range []string{"Bearer", "bearer"} {
		resp := doProtected(t, scheme+" "+token)

		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("skema %q: status = %d, want 200", scheme, resp.StatusCode)
		}

		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}

		if body["id"] != "u-42" || body["role"] != "trainer" {
			t.Errorf("identitas salah: %v", body)
		}
	}
}

func TestCurrentUserWithoutRequireAuth(t *testing.T) {
	app := fiber.New()

	app.Get("/open", func(c *fiber.Ctx) error {
		if _, ok := CurrentUser(c); ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		return c.SendStatus(fiber.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/open", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Error("CurrentUser harus mengembalikan ok=false kalau RequireAuth tidak dipasang")
	}
}
