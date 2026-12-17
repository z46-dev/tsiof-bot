package main

import (
	"github.com/alexflint/go-arg"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tsiof-bot/src/app"
	"github.com/z46-dev/tsiof-bot/src/config"
	"github.com/z46-dev/tsiof-bot/src/data"
	"github.com/z46-dev/tsiof-bot/src/db"
)

type (
	arguments struct {
		ConfigFile string              `arg:"-c,--config" help:"Path to config.toml file" default:"config.toml"`
		AddClans   *subcommandAddClans `arg:"subcommand:add-clans" help:"Add clans to the database"`
	}

	subcommandAddClans struct {
		ClanIDs []int `arg:"positional,required" help:"List of clan IDs to add"`
	}
)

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

	if err = db.Init(log); err != nil {
		log.Panicf("Failed to init database: %v\n", err)
	}

	if err = data.Init(); err != nil {
		log.Panicf("Failed to init data: %v\n", err)
	}

	if args.AddClans != nil {
		if err = data.AddClans(args.AddClans.ClanIDs...); err != nil {
			log.Panicf("Failed to add clans: %v\n", err)
		}

		return
	}

	go func() {
		if err = data.RefreshClans(); err != nil {
			log.Panicf("Failed to refresh clans: %v\n", err)
		}
	}()

	if err = app.Init(log); err != nil {
		log.Panicf("Failed to init app: %v\n", err)
	}
}
