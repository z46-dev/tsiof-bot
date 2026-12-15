package data

import (
	"context"
	"slices"
	"time"

	"github.com/IceflowRE/go-wargaming/v4/wargaming"
	"github.com/IceflowRE/go-wargaming/v4/wargaming/wows"
	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tsiof-bot/src/db"
)

// Updates and reconciles the clan records in the database with the latest data from the API.
func RefreshClans() (err error) {
	if client == nil {
		err = errNotInitClient
		return
	}

	var (
		existingClans   []*db.Clan
		existingMembers []*db.ClanMember
		clanIDs         []int
		rawClans        map[int]*wows.ClansInfo
	)

	if existingClans, err = db.Clans.Select().All(context.Background()); err != nil {
		return
	}

	if existingMembers, err = db.ClanMembers.Select().All(context.Background()); err != nil {
		return
	}

	for _, value := range existingClans {
		clanIDs = append(clanIDs, value.ID)
	}

	if rawClans, _, err = splitArrayIntoPartsAndConsumeMapResponse(clanIDs, 100, func(ctx context.Context, reqDataPart []int) (part map[int]*wows.ClansInfo, meta *wargaming.GenericMeta, err error) {
		part, meta, err = client.ClansInfo(ctx, wargaming.RealmNa, reqDataPart, &wows.ClansInfoOptions{
			Extra: []string{"members"},
		})

		return
	}); err != nil {
		return
	}

	var rawMembers []*wows.ClansAccountinfo
	for _, clan := range rawClans {
		for _, member := range clan.Members {
			member.ClanId = clan.ClanId // Not populated via req as of 12/15/2026
			rawMembers = append(rawMembers, member)
		}
	}

	err = db.Driver.Transaction(context.Background(), func(tx *gosqlite.Tx) (txErr error) {
		var currentIDs []int = make([]int, 0, len(rawClans))
		for id, rawClan := range rawClans {
			var (
				clan  *db.Clan
				isNew bool
			)

			currentIDs = append(currentIDs, id)
			for _, existingClan := range existingClans {
				if existingClan.ID == id {
					clan = existingClan
					break
				}
			}

			if clan == nil {
				clan = &db.Clan{ID: id, ManagedSince: time.Now()}
				isNew = true
			}

			clan.Name = *rawClan.Name
			clan.Tag = *rawClan.Tag
			clan.LastUpdated = time.Now()
			clan.Active = true
			clan.MemberCount = *rawClan.MembersCount

			if isNew {
				if txErr = db.Clans.Insert(context.Background(), tx, clan); txErr != nil {
					return
				}
			} else {
				if _, txErr = db.Clans.Update(tx).Where(db.ClansIDs.Eq(id)).SetRow(clan).Exec(context.Background()); txErr != nil {
					return
				}
			}
		}

		for _, oldClan := range existingClans {
			if slices.Contains(currentIDs, oldClan.ID) {
				continue
			}

			oldClan.Active = false
			if _, txErr = db.Clans.Update(tx).Where(db.ClansIDs.Eq(oldClan.ID)).SetRow(oldClan).Exec(context.Background()); txErr != nil {
				return
			}
		}

		// Reconcile clan members
		var currentMemberIDs []int = make([]int, 0, len(rawMembers))
		for _, rawMember := range rawMembers {
			var (
				member *db.ClanMember
				isNew  bool
			)

			currentMemberIDs = append(currentMemberIDs, *rawMember.AccountId)
			for _, existingMember := range existingMembers {
				if existingMember.AccountID == *rawMember.AccountId {
					member = existingMember
					break
				}
			}

			if member == nil {
				member = &db.ClanMember{AccountID: *rawMember.AccountId}
				isNew = true
			}

			member.ClanID = *rawMember.ClanId
			member.Role = db.WargamingAPINameToClanMemberRole(*rawMember.Role)
			member.Nickname = *rawMember.AccountName

			if isNew {
				if txErr = db.ClanMembers.Insert(context.Background(), tx, member); txErr != nil {
					return
				}
			} else {
				if _, txErr = db.ClanMembers.Update(tx).Where(db.ClanMembersAccountIDs.Eq(member.AccountID)).SetRow(member).Exec(context.Background()); txErr != nil {
					return
				}
			}
		}

		for _, oldMember := range existingMembers {
			if slices.Contains(currentMemberIDs, oldMember.AccountID) {
				continue
			}

			if _, txErr = db.ClanMembers.Delete(tx).Where(db.ClanMembersAccountIDs.Eq(oldMember.AccountID)).Exec(context.Background()); txErr != nil {
				return
			}
		}

		return
	})

	return
}

func RefreshUsers() (err error) {
	return
}

// Adds empty clan records into the database
// Does not refresh the records from the API
func AddClans(clanIDs ...int) (err error) {
	err = db.Driver.Transaction(context.Background(), func(tx *gosqlite.Tx) (txErr error) {
		for _, id := range clanIDs {
			var clan *db.Clan
			if clan, err = db.Clans.Select().Where(db.ClansIDs.Eq(id)).First(context.Background()); err == nil || clan != nil {
				continue
			}

			clan = &db.Clan{
				ID:           id,
				ManagedSince: time.Now(),
				Active:       false,
			}

			if err = db.Clans.Insert(context.Background(), nil, clan); err != nil {
				return
			}
		}

		return
	})

	return
}
