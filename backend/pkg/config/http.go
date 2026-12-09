package config

import (
	"time"

	"github.com/lasagna67/mirea-match/backend/pkg/envfile"
)

type HTTPConfig struct {
	Host              string
	Port              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

func ReadHTTP(values envfile.Values, defaultPort string) (HTTPConfig, error) {
	host, port, err := readAddress(values, "HTTP", defaultPort)
	if err != nil {
		return HTTPConfig{}, err
	}

	http := HTTPConfig{Host: host, Port: port}
	if err := readDurations(values,
		durationSetting{"HTTP_READ_HEADER_TIMEOUT", "5s", &http.ReadHeaderTimeout},
		durationSetting{"HTTP_READ_TIMEOUT", "15s", &http.ReadTimeout},
		durationSetting{"HTTP_WRITE_TIMEOUT", "15s", &http.WriteTimeout},
		durationSetting{"HTTP_IDLE_TIMEOUT", "1m", &http.IdleTimeout},
	); err != nil {
		return HTTPConfig{}, err
	}

	return http, nil
}
