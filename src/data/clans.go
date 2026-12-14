package data

import (
	"context"

	"github.com/z46-dev/tsiof-bot/src/db"
)

func RefreshClans() (err error) {
	if client == nil {
		err = errNotInitClient
		return
	}

	var existing []*db.Clan
	if existing, err = db.Clans.Select().All(context.Background()); err != nil {
		return
	}

	var ids []int = make([]int, len(existing))
	for i, value := range existing {
		ids[i] = value.ID
	}

	return
}
