package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// RabbitMQ
	RabbitURI      string
	RabbitExchange string
	RabbitQueue    string
	RabbitPrefetch int
	RabbitDurable  bool

	// Redis (idempotência)
	RedisAddr     string
	RedisPassword string
	RedisDB       string

	// Bot
	BotUserID    string
	StooqBaseURL string
}

func Load() Config {

	_ = godotenv.Load()

	return Config{
		// RabbitMQ
		RabbitURI:      getEnv("RABBITMQ_URI", "amqp://guest:guest@localhost:5672/"),
		RabbitExchange: getEnv("RABBITMQ_EXCHANGE", "financial-chat"),
		RabbitQueue:    getEnv("RABBITMQ_QUEUE", "bot.stock.command.q"),
		RabbitPrefetch: getEnvAsInt("RABBITMQ_PREFETCH", 10),
		RabbitDurable:  getEnvAsBool("RABBITMQ_DURABLE", true),

		// Redis
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", "financial"),
		RedisDB:       getEnv("REDIS_DB", "0"),

		// Bot
		BotUserID:    getEnv("BOT_USER_ID", "bot-system"),
		StooqBaseURL: getEnv("STOOQ_BASE_URL", "https://stooq.com/q/l/"),
	}
}

// helpers -------------------------

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		var i int
		_, err := fmt.Sscanf(v, "%d", &i)
		if err == nil {
			return i
		}
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		switch v {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		}
	}
	return fallback
}
