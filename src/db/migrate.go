package db

import (
	"context"
	"fmt"

	"github.com/z46-dev/gosqlite"
)

func migrate() (err error) {

	var (
		strategy *gosqlite.AutoMigrationStrategy
		report   gosqlite.AutoMigrationReport
	)

	if strategy, report, err = Driver.CreateAutoMigrationStrategy(context.Background(), Clan{}, ClanMember{}, ClanMemberAuthentication{}); err != nil {
		return
	}

	if report.CanApply() {
		if err = Driver.ApplyAutoMigrationStrategy(context.Background(), strategy); err != nil {
			return
		}
	} else {
		err = fmt.Errorf("cannot apply migration strategy: %v", report)
	}

	return
}
