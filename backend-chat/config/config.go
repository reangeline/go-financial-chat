package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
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
	HttpAddr           string
	AppEnv             string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	RedisAddr          string
	RedisPassword      string
	RedisDB            string
	SecretJWT          string
	RabbitURI          string
	RabbitExchange     string
	RabbitExchangeKind string
	RabbitDurable      bool
	RabbitQueue        string
	StooqBaseURL       string
	BotUserID          string

	RabbitResultQueue   string // ex.: "bot.stock.result.q" (adicione no config)
	RabbitResultBinding string
}

func Load() Config {

	_ = godotenv.Load()

	return Config{
		HttpAddr:   getenv("HTTP_ADDR", "8080"),
		DBHost:     getenv("DB_HOST", "localhost"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBUser:     getenv("DB_USER", "app"),
		DBPassword: getenv("DB_PASSWORD", ""),
		DBName:     getenv("DB_NAME", "postgres"),

		RedisAddr:     getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getenv("REDIS_PASSWORD", ""),
		RedisDB:       getenv("REDIS_DB", "0"),
		SecretJWT:     getenv("SECRET_JWT", "secret"),

		RabbitURI:          getenv("RABBIT_URI", "amqp://guest:guest@localhost:5672/"),
		RabbitExchange:     getenv("RABBIT_EXCHANGE", "financial-chat"),
		RabbitExchangeKind: getenv("RABBIT_EXCHANGE_KIND", "topic"),
		RabbitDurable:      getenv("RABBIT_DURABLE", "true") == "true",

		RabbitQueue:  getenv("RABBIT_QUEUE", "bot-queue"),
		StooqBaseURL: getenv("STOOQ_BASE_URL", "https://stooq.com/q/l/?f=sd2t2ohlcv&h&e=csv&s="),
		BotUserID:    getenv("BOT_USER_ID", "bot-1"),
		AppEnv:       getenv("APP_ENV", "development"), // development | production

		RabbitResultQueue:   getenv("RABBIT_RESULT_QUEUE", "bot.stock.result.q"), // ex.: "bot.stock.result.q" (adicione no config)
		RabbitResultBinding: getenv("RABBIT_RESULT_BINDING", "bot.stock.result"),
	}
}
