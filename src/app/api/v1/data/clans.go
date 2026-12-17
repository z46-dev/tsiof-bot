package data

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tsiof-bot/src/db"
)

// getClans reports the API's health status.
func getClans(ctx fiber.Ctx) (err error) {
	var (
		clans  []*db.Clan
		clanID string = ctx.Params("clan_id")
		limit  int
	)

	if limit, err = getLimitQuery(ctx); err != nil {
		return
	}

	var selectBuilder *gosqlite.SelectQuery[db.Clan] = db.Clans.Select()

	if clanID != "" {
		selectBuilder = selectBuilder.Where(db.ClansIDs.Eq(clanID))
	}

	if clans, err = selectBuilder.Limit(limit).All(ctx.Context()); err != nil {
		log.Errorf("Failed to load clans from database: %v\n", err)
		err = fiber.NewError(fiber.StatusInternalServerError, "Could not load clans from database")
		return
	}

	ctx.Status(fiber.StatusOK).JSON(clans)
	return
}
