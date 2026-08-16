package config

import "os"

type Config struct {
	HTTPAddr string
	DBPath   string
}

func Load() Config {
	return Config{
		HTTPAddr: envOrDefault("HTTP_ADDR", ":18002"),
		DBPath:   envOrDefault("DB_PATH", "reading-notes.db"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
