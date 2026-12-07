package helper

import (
	"context"
	"regexp"
	"time"

	"github.com/gofiber/fiber/v2"
)

const requestTimeout = 5 * time.Second

var uuidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

func RequestContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.UserContext(), requestTimeout)
}

func IsUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func ParamID(c *fiber.Ctx) (string, bool) {
	id := c.Params("id")

	return id, IsUUID(id)
}