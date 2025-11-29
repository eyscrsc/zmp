package config

import (
	"os"
)

type AppConfig struct {
	Port     string
	LogLevel string
}

func Load() AppConfig {
	port := os.Getenv("ZMP_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	logLevel := os.Getenv("ZMP_LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	return AppConfig{
		Port:     port,
		LogLevel: logLevel,
	}
}

