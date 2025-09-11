package config

import (
	"os"
	"strings"
)

func getenv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}

	if b, err := os.ReadFile("/run/secrets/" + key); err == nil {
		if v := strings.TrimSpace(string(b)); v != "" {
			return v
		}
	}
	return def
}

type Config struct {
	HttpAddr   string
	AppEnv     string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func Load() Config {
	return Config{
		HttpAddr:   getenv("HTTP_ADDR", "8080"),
		DBHost:     getenv("DB_HOST", "localhost"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBUser:     getenv("DB_USER", "app"),
		DBPassword: getenv("DB_PASSWORD", ""),
		DBName:     getenv("DB_NAME", "postgres"),
	}
}
