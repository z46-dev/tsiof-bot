package data

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tsiof-bot/src/db"
)

// getClanMembers reports the API's health status.
func getClanMembers(ctx fiber.Ctx) (err error) {
	var (
		members []*db.ClanMember
		clanID  string = ctx.Params("clan_id")
		limit   int
	)

	if limit, err = getLimitQuery(ctx); err != nil {
		return
	}

	var selectBuilder *gosqlite.SelectQuery[db.ClanMember] = db.ClanMembers.Select()

	if clanID != "" {
		selectBuilder = selectBuilder.Where(db.ClanMembersClanIDs.Eq(clanID))
	}

	if members, err = selectBuilder.Limit(limit).All(ctx.Context()); err != nil {
		log.Errorf("Failed to load clan members from database: %v\n", err)
		err = fiber.NewError(fiber.StatusInternalServerError, "Could not load clan members from database")
		return
	}

	ctx.Status(fiber.StatusOK).JSON(members)
	return
}
