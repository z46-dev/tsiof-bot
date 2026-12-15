package data

import (
	"context"
	"errors"
	"maps"
	"strings"

	"github.com/IceflowRE/go-wargaming/v4/wargaming"
	"github.com/z46-dev/tsiof-bot/src/config"
)

var (
	wgClient         *wargaming.Client
	client           *wargaming.WowsService
	errNotInitClient error = errors.New("wargaming client not initialized")
	realm            wargaming.Realm
)

func Init() (err error) {
	if wgClient != nil {
		err = errors.New("wargaming client already initialized")
		return
	}

	wgClient = wargaming.NewClient(config.Conf.WargamingAPI.ClientID, nil)
	client = wgClient.Wows

	switch strings.ToLower(config.Conf.WargamingAPI.Realm) {
	case "na":
		realm = wargaming.RealmNa
	case "eu":
		realm = wargaming.RealmEu
	case "asia":
		realm = wargaming.RealmAsia
	default:
		err = errors.New("invalid wargaming realm")
		return
	}

	return
}

func consumeAllPagesOfMapResponse[K comparable, V any](mkRequest func(ctx context.Context, pg int) (part map[K]V, meta *wargaming.GenericMeta, err error)) (output map[K]V, finalMeta *wargaming.GenericMeta, err error) {
	var page int = 1
	output = make(map[K]V)

	for {
		var (
			partData map[K]V
			partMeta *wargaming.GenericMeta
			partErr  error
		)

		if partData, partMeta, partErr = mkRequest(context.Background(), page); partErr != nil {
			err = partErr
			return
		}

		maps.Copy(output, partData)

		if partMeta == nil || partMeta.PageTotal == nil {
			finalMeta = partMeta
			return
		}

		if page >= *partMeta.PageTotal {
			finalMeta = partMeta
			return
		}

		page++
	}
}

func splitArrayIntoPartsAndConsumeMapResponse[K comparable, V any, L any](requestData []L, maxPartLength int, mkRequest func(ctx context.Context, reqDataPart []L) (part map[K]V, meta *wargaming.GenericMeta, err error)) (output map[K]V, finalMeta *wargaming.GenericMeta, err error) {
	var slice []L
	output = make(map[K]V)

	for len(requestData) > 0 {
		slice = requestData[0:min(maxPartLength, len(requestData))]
		requestData = requestData[len(slice):]

		var (
			partData map[K]V
			partErr  error
		)

		if partData, finalMeta, partErr = mkRequest(context.Background(), slice); partErr != nil {
			err = partErr
			return
		}

		maps.Copy(output, partData)
	}

	return
}
