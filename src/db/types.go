package db

import "time"

type (
	Clan struct {
		ID           int       `gosqlite:"id,pKey" json:"id"`
		Tag          string    `gosqlite:"tag" json:"tag"`
		Name         string    `gosqlite:"name" json:"name"`
		MemberCount  int       `gosqlite:"member_count" json:"member_count"`
		Active       bool      `gosqlite:"active" json:"active"`
		ManagedSince time.Time `gosqlite:"managed_since" json:"managed_since"`
		LastUpdated  time.Time `gosqlite:"last_updated" json:"last_updated"`
	}

	ClanMember struct {
		AccountId int    `gosqlite:"account_id,pKey" json:"account_id"`
		Nickname  string `gosqlite:"nickname" json:"nickname"`
		ClanId    int    `gosqlite:"clan_id,fKey:Clan.id" json:"clan_id"`
	}
)
