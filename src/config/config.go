package config

import "github.com/z46-dev/goconf"

type Config struct {
	WebServer struct {
	} `toml:"webserver"`
	Database struct {
	} `toml:"database"`
	DiscordBot struct {
	} `toml:"discordbot"`
	WargamingAPI struct {
		ClientID string `toml:"clientid" validate:"required"`
	} `toml:"wargamingapi"`
}

var Conf Config

func Init(path string) (err error) {
	Conf, err = goconf.LoadConfig[Config](path, goconf.WithFormat(goconf.FormatTOML), goconf.WithIndentSpaces(4), goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry))
	return
}
