package config

import (
	"os"
	"time"
)

type Config struct {
	Port         string
	DataFile     string
	LogLevel     string
	GinMode      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Load() *Config {
	return &Config{
		Port:         getEnv("PORT", "8080"),
		DataFile:     getEnv("DATA_FILE", "data/items.json"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		GinMode:      getEnv("GIN_MODE", "release"),
		ReadTimeout:  getEnvDuration("READ_TIMEOUT", "30s"),
		WriteTimeout: getEnvDuration("WRITE_TIMEOUT", "30s"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvDuration(key, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	if d, err := time.ParseDuration(defaultValue); err == nil {
		return d
	}
	return 30 * time.Second
}
