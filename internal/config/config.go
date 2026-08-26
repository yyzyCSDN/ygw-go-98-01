package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr          string
	RecordDir     string
	WebDir        string
	TimeoutMillis int
	ReadyFile     string
}

func Load() Config {
	return Config{
		Addr:          env("STREET_ADDR", ":8080"),
		RecordDir:     env("STREET_RECORD_DIR", "records"),
		WebDir:        env("STREET_WEB_DIR", "web"),
		TimeoutMillis: envInt("STREET_CONFIRM_TIMEOUT_MS", 5000),
		ReadyFile:     env("STREET_READY_FILE", ""),
	}
}

func (c Config) Timeout() time.Duration {
	return time.Duration(c.TimeoutMillis) * time.Millisecond
}

func env(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}
