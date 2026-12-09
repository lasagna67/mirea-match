package config

import "github.com/lasagna67/mirea-match/backend/pkg/envfile"

type LoggingConfig struct {
	Level    string
	Encoding string
}

func ReadLogging(values envfile.Values) LoggingConfig {
	return LoggingConfig{
		Level:    values.Get("LOGGING_LEVEL", "info"),
		Encoding: values.Get("LOGGING_ENCODING", "json"),
	}
}
