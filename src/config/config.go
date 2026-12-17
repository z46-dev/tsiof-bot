package config

import "github.com/z46-dev/goconf"

type Config struct {
	WebServer struct {
		BindAddress    string `json:"bind_address" default:"[::]:1945" validate:"required"`
		AllowedOrigins string `json:"allowed_origins" default:"http://localhost:5500,http://127.0.0.1:5500,http://[::1]:5500"`
		TLS_Directory  string `json:"tls_directory" default:""`
	} `toml:"webserver"`
	Database struct {
	} `toml:"database"`
	DiscordBot struct {
	} `toml:"discordbot"`
	WargamingAPI struct {
		ClientID string `toml:"clientid" validate:"required"`
		Realm    string `toml:"realm" validate:"required" default:"na"`
	} `toml:"wargamingapi"`
}

var Conf Config

func Init(path string) (err error) {
	Conf, err = goconf.LoadConfig[Config](path, goconf.WithFormat(goconf.FormatTOML), goconf.WithIndentSpaces(4), goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry))
	return
}
