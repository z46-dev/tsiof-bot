package db

import (
	"time"
)

type (
	ClanMemberRole uint8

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
		AccountID int            `gosqlite:"account_id,pKey" json:"account_id"`
		Nickname  string         `gosqlite:"nickname" json:"nickname"`
		ClanID    int            `gosqlite:"clan_id,fKey:Clan.id" json:"clan_id"`
		Role      ClanMemberRole `gosqlite:"role" json:"role"`
	}

	ClanMemberAuthentication struct {
		AccountID   int       `gosqlite:"account_id,pKey,fKey:ClanMember.account_id,onDelete:cascade" json:"account_id"`
		AccessToken string    `gosqlite:"access_token" json:"access_token"`
		ExpiresAt   time.Time `gosqlite:"expires_at" json:"expires_at"`
		CreatedAt   time.Time `gosqlite:"created_at" json:"created_at"`
		LastUpdated time.Time `gosqlite:"last_updated" json:"last_updated"`
	}
)

const (
	ClanMemberRoleCommander ClanMemberRole = iota
	ClanMemberRoleExecutiveOfficer
	ClanMemberRoleRecruiter
	ClanMemberRoleCommissionedOfficer
	ClanMemberRoleLineOfficer
	ClanMemberRoleMidshipman
)

func (r ClanMemberRole) String() (name string) {
	switch r {
	case ClanMemberRoleCommander:
		name = "Commander"
	case ClanMemberRoleExecutiveOfficer:
		name = "Executive Officer"
	case ClanMemberRoleRecruiter:
		name = "Recruiter"
	case ClanMemberRoleCommissionedOfficer:
		name = "Commissioned Officer"
	case ClanMemberRoleLineOfficer:
		name = "Line Officer"
	case ClanMemberRoleMidshipman:
		name = "Midshipman"
	default:
		name = "Unknown"
	}

	return
}

func WargamingAPINameToClanMemberRole(name string) (role ClanMemberRole) {
	switch name {
	case "commander":
		role = ClanMemberRoleCommander
	case "executive_officer":
		role = ClanMemberRoleExecutiveOfficer
	case "recruitment_officer":
		role = ClanMemberRoleRecruiter
	case "combat_officer":
		role = ClanMemberRoleCommissionedOfficer
	case "private":
		role = ClanMemberRoleLineOfficer
	case "recruit":
		role = ClanMemberRoleMidshipman
	default:
		role = ClanMemberRole(255)
	}

	return
}
