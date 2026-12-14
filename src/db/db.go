package db

import (
	"context"
	"errors"

	"github.com/z46-dev/golog"
	"github.com/z46-dev/gosqlite"
)

var (
	Driver *gosqlite.Driver

	Clans    *gosqlite.Table[Clan]
	ClansIDs gosqlite.Column[Clan]

	ClanMembers          *gosqlite.Table[ClanMember]
	ClanMemberAccountIDs gosqlite.Column[ClanMember]
)

func Init(log *golog.Logger) (err error) {
	var ctx context.Context = context.Background()

	if Driver, err = gosqlite.Open("clan.db"); err != nil {
		err = errors.New("failed to open database: " + err.Error())
		return
	}

	if Clans, err = gosqlite.CreateTable[Clan](ctx, Driver); err != nil {
		err = errors.New("failed to create clans table: " + err.Error())
		return
	}

	if ClansIDs, err = Clans.Column("id"); err != nil {
		err = errors.New("failed to get clans.id column: " + err.Error())
		return
	}

	if ClanMembers, err = gosqlite.CreateTable[ClanMember](ctx, Driver); err != nil {
		err = errors.New("failed to create clan_members table: " + err.Error())
		return
	}

	if ClanMemberAccountIDs, err = ClanMembers.Column("account_id"); err != nil {
		err = errors.New("failed to get clan_members.account_id column: " + err.Error())
		return
	}

	err = migrate()
	return
}
