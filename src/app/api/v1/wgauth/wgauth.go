package wgauth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
)

// Init registers Wargaming Authentication API routes.
func Init(apiGroup fiber.Router, _log *golog.Logger) (err error) {
	var wgauth fiber.Router = apiGroup.Group("/wgauth")

	wgauth.Get("/test", Test)
	return
}

// Test reports the API's health status.
func Test(ctx fiber.Ctx) (err error) {
	err = ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"nominal": true,
	})

	return
}
