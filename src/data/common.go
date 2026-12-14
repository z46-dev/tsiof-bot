package data

import (
	"errors"

	"github.com/IceflowRE/go-wargaming/v4/wargaming"
	"github.com/z46-dev/tsiof-bot/src/config"
)

var (
	client           *wargaming.Client
	errNotInitClient error = errors.New("wargaming client not initialized")
)

func Init() (err error) {
	if client != nil {
		err = errors.New("wargaming client already initialized")
		return
	}

	client = wargaming.NewClient(config.Conf.WargamingAPI.ClientID, nil)
	return
}
