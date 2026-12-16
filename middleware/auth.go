package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/GanisSayogyo/gym-management-system/helper"
)

// ctxKey bertipe khusus supaya kunci Locals tidak bisa bentrok dengan
// kunci string milik middleware lain.
type ctxKey string

const (
	localUserID ctxKey = "auth_user_id"
	localRole   ctxKey = "auth_role"
)

// AuthUser adalah identitas pengguna yang sudah lolos autentikasi.
type AuthUser struct {
	ID   string
	Role string
}

// CurrentUser mengambil identitas pengguna yang disimpan RequireAuth.
// ok bernilai false kalau handler dipanggil tanpa melewati RequireAuth.
func CurrentUser(c *fiber.Ctx) (AuthUser, bool) {
	id, okID := c.Locals(localUserID).(string)
	role, okRole := c.Locals(localRole).(string)

	if !okID || !okRole || id == "" || role == "" {
		return AuthUser{}, false
	}

	return AuthUser{ID: id, Role: role}, true
}

// RequireAuth menolak request tanpa token Bearer yang valid dengan 401.
func RequireAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		if header == "" {
			return unauthorized(c, "token autentikasi diperlukan")
		}

		scheme, token, found := strings.Cut(header, " ")
		token = strings.TrimSpace(token)

		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
			return unauthorized(c, "header Authorization harus berformat: Bearer <token>")
		}

		claims, err := helper.ParseToken(jwtSecret, token)
		if err != nil {
			return unauthorized(c, "token tidak valid atau sudah kedaluwarsa")
		}

		c.Locals(localUserID, claims.UserID)
		c.Locals(localRole, claims.Role)

		return c.Next()
	}
}

func unauthorized(c *fiber.Ctx, message string) error {
	c.Set(fiber.HeaderWWWAuthenticate, "Bearer")

	return helper.Fail(c, fiber.StatusUnauthorized, message)
}
