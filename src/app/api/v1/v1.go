package v1

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tsiof-bot/src/app/api/v1/data"
	"github.com/z46-dev/tsiof-bot/src/app/api/v1/wgauth"
)

// Init registers version 1 API routes.
func Init(apiGroup fiber.Router, _log *golog.Logger) (err error) {
	var v1 fiber.Router = apiGroup.Group("/v1")

	v1.Get("/health", Health)

	wgauth.Init(v1, _log)
	data.Init(v1, _log)
	return
}

// Health reports the API's health status.
func Health(ctx fiber.Ctx) (err error) {
	err = ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"nominal": true,
	})

	return
}
