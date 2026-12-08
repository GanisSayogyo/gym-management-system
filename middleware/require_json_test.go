package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequireJSONMediaType(t *testing.T) {
	app := fiber.New()
	app.Post("/", RequireJSON, func(c *fiber.Ctx) error {
		var request map[string]string
		if err := c.BodyParser(&request); err != nil || request["value"] != "ok" {
			return c.SendStatus(fiber.StatusBadRequest)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	for _, test := range []struct {
		mediaType string
		want      int
	}{
		{"application/json", fiber.StatusNoContent},
		{"Application/JSON; charset=utf-8", fiber.StatusNoContent},
		{"application/jsonp", fiber.StatusUnsupportedMediaType},
		{"text/plain", fiber.StatusUnsupportedMediaType},
		{"", fiber.StatusUnsupportedMediaType},
	} {
		t.Run(test.mediaType, func(t *testing.T) {
			req := httptest.NewRequest(fiber.MethodPost, "/", strings.NewReader(`{"value":"ok"}`))
			if test.mediaType != "" {
				req.Header.Set(fiber.HeaderContentType, test.mediaType)
			}
			response, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != test.want {
				t.Fatalf("got status %d, want %d", response.StatusCode, test.want)
			}
		})
	}
}
