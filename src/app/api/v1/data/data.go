package data

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
)

var log *golog.Logger

// Init registers Wargaming Authentication API routes.
func Init(apiGroup fiber.Router, _log *golog.Logger) (err error) {
	log = _log
	var data fiber.Router = apiGroup.Group("/data")

	data.Get("/clans", getClans)
	data.Get("/clans/members/:clan_id", getClanMembers)
	return
}

func getLimitQuery(ctx fiber.Ctx) (limit int, err error) {
	if limit, err = strconv.Atoi(ctx.Query("limit", "100")); err != nil {
		log.Errorf("Failed to parse limit query parameter: %v\n", err)
		err = fiber.NewError(fiber.StatusBadRequest, "Invalid limit query parameter")
	} else if limit < 1 {
		log.Errorf("Limit query parameter out of range: %d\n", limit)
		err = fiber.NewError(fiber.StatusBadRequest, "Limit query parameter must be greater than 0")
	}

	return
}
