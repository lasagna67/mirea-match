package config

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

func readAddress(values envfile.Values, transport, defaultPort string) (host, port string, err error) {
	key := transport + "_PORT"
	port = values.Get(key, defaultPort)
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", "", fmt.Errorf("%s must be a number from 0 to 65535: %w", key, err)
	}
	return values.Get(transport+"_HOST", "0.0.0.0"), port, nil
}

type durationSetting struct {
	key      string
	fallback string
	target   *time.Duration
}

func readDurations(values envfile.Values, settings ...durationSetting) error {
	for _, setting := range settings {
		duration, err := time.ParseDuration(values.Get(setting.key, setting.fallback))
		if err != nil || duration <= 0 {
			return fmt.Errorf("%s must be a positive duration", setting.key)
		}
		*setting.target = duration
	}
	return nil
}
