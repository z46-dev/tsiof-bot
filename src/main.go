package main

import (
	"context"
	"encoding/json"

	"github.com/IceflowRE/go-wargaming/v4/wargaming"
	"github.com/IceflowRE/go-wargaming/v4/wargaming/wows"
	"github.com/alexflint/go-arg"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tsiof-bot/src/config"
)

type arguments struct {
	ConfigFile string `arg:"-c,--config" help:"Path to config.toml file" default:"config.toml"`
}

func ptrFor[T any](v T) *T { return &v }

func main() {
	var (
		log  *golog.Logger = golog.New().Prefix("[TSIOF]", golog.BoldBlue).Timestamp()
		err  error
		args arguments
	)

	arg.MustParse(&args)

	if err = config.Init(args.ConfigFile); err != nil {
		log.Panicf("Failed to init config.toml: %v\n", err)
	}

	client := wargaming.NewClient(config.Conf.WargamingAPI.ClientID, nil)
	{
		res, _, err := client.Wows.ClansList(context.Background(), wargaming.RealmNa, &wows.ClansListOptions{
			Search: ptrFor("The Ship is on"),
		})

		if err == nil {
			// print them to console
			for _, value := range res {
				log.Infof("Clan [%d] %s (%s) has %d members\n", *value.ClanId, *value.Name, *value.Tag, *value.MembersCount)
				if res, _, err := client.Wows.ClansInfo(context.Background(), wargaming.RealmNa, []int{*value.ClanId}, &wows.ClansInfoOptions{}); err != nil {
					log.Errorf("Failed to get clans glossary: %v\n", err)
				} else {
					if jsonBytes, err := json.MarshalIndent(res, "", "  "); err != nil {
						log.Errorf("Failed to marshal clans glossary: %v\n", err)
					} else {
						log.Infof("Clans glossary: %s\n", string(jsonBytes))
					}
				}

			}
		} else {
			log.Errorf("Failed to get clans: %v\n", err)
		}
	}
	{
		res, _, err := client.Wows.AccountList(context.Background(), wargaming.RealmNa, "z4600", nil)

		if err == nil {
			// print them to console
			for _, value := range res {
				log.Infof("Account %s (%d)\n", *value.Nickname, *value.AccountId)
			}
		} else {
			log.Errorf("Failed to get users: %v\n", err)
		}
	}

}
