package db

import (
	"context"
	"errors"

	"github.com/z46-dev/golog"
	"github.com/z46-dev/gosqlite"
)

var (
	Driver                              *gosqlite.Driver
	Clans                               *gosqlite.Table[Clan]
	ClansIDs                            gosqlite.Column[Clan]
	ClanMembers                         *gosqlite.Table[ClanMember]
	ClanMembersAccountIDs               gosqlite.Column[ClanMember]
	ClanMembersClanIDs                  gosqlite.Column[ClanMember]
	ClanMembersAuthentication           *gosqlite.Table[ClanMemberAuthentication]
	ClanMembersAuthenticationAccountIDs gosqlite.Column[ClanMemberAuthentication]
)

func Init(log *golog.Logger) (err error) {
	var ctx context.Context = context.Background()

	if Driver, err = gosqlite.Open("clan.db"); err != nil {
		err = errors.New("failed to open database: " + err.Error())
		return
	}

	if err = migrate(); err != nil {
		err = errors.New("failed to migrate database: " + err.Error())
		return
	}

	if Clans, err = gosqlite.CreateTable[Clan](ctx, Driver); err != nil {
		err = errors.New("failed to create clans table: " + err.Error())
		return
	}

	if ClansIDs, err = Clans.Column("ID"); err != nil {
		err = errors.New("failed to get clans.id column: " + err.Error())
		return
	}

	if ClanMembers, err = gosqlite.CreateTable[ClanMember](ctx, Driver); err != nil {
		err = errors.New("failed to create clan_members table: " + err.Error())
		return
	}

	if ClanMembersAccountIDs, err = ClanMembers.Column("AccountID"); err != nil {
		err = errors.New("failed to get clan_members.account_id column: " + err.Error())
		return
	}

	if ClanMembersClanIDs, err = ClanMembers.Column("ClanID"); err != nil {
		err = errors.New("failed to get clan_members.clan_id column: " + err.Error())
		return
	}

	if ClanMembersAuthentication, err = gosqlite.CreateTable[ClanMemberAuthentication](ctx, Driver); err != nil {
		err = errors.New("failed to create clan_members_authentication table: " + err.Error())
		return
	}

	if ClanMembersAuthenticationAccountIDs, err = ClanMembersAuthentication.Column("AccountID"); err != nil {
		err = errors.New("failed to get clan_members_authentication.account_id column: " + err.Error())
		return
	}

	return
}
