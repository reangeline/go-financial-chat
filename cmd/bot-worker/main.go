// cmd/bot-worker/main.go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	configs "github.com/reangeline/go-financial-chat/config"

	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"

	botinfra "github.com/reangeline/go-financial-chat/internal/infra/bot"
	redisidem "github.com/reangeline/go-financial-chat/internal/infra/idempotency/redis"
	rabbitmq "github.com/reangeline/go-financial-chat/internal/infra/queue/rabbitmq"
	stooq "github.com/reangeline/go-financial-chat/internal/infra/quote/stooq"
	repo "github.com/reangeline/go-financial-chat/internal/infra/repository/postgres"

	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := configs.Load()

	// ---- Postgres DSN ----
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("bot-worker: db open: %v", err)
	}
	defer db.Close()

	// ---- Redis (idempotência) ----
	dbIndex, err := strconv.Atoi(cfg.RedisDB)
	if err != nil {
		log.Fatalf("bot-worker: invalid RedisDB: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       dbIndex,
	})

	// ---- Dependências do processor ----
	msgRepo := repo.NewMessageRepository(db)
	persister := botinfra.NewRepoPersister(msgRepo) // salva resposta do bot no Postgres

	// Worker não tem Hub in-memory → broadcaster = nil
	responder := botinfra.NewDefaultResponder(persister, nil)

	// Provider de cotações
	quotes := stooq.NewProvider(cfg.StooqBaseURL, nil)

	// Idempotência (Redis)
	idem := redisidem.NewStore(rdb, "idem")

	// Bot user (id seedado na tabela users)
	botUserID := cfg.BotUserID
	if botUserID == "" {
		log.Fatal("bot-worker: missing BotUserID (configure BOT_USER_ID)")
	}

	processor := botinfra.NewStockProcessor(quotes, idem, responder, botUserID)

	// ---- RabbitMQ Consumer + Runner ----
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Exchange e queue vindos do config; a routing key é a do contrato
	exchange := cfg.RabbitExchange
	queueName := cfg.RabbitQueue
	if queueName == "" {
		queueName = "bot.stock.command.q"
	}

	consumer, err := rabbitmq.NewRabbitConsumer(ctx, cfg.RabbitURI, exchange, queueName, 10, true)
	if err != nil {
		log.Fatalf("bot-worker: rabbit consumer: %v", err)
	}
	defer consumer.Close(context.Background())

	runner := botinfra.NewQueueRunner(consumer, contract_job.TopicStockCommand, processor)

	log.Printf("bot-worker up | exchange=%s queue=%s key=%s", exchange, queueName, contract_job.TopicStockCommand)
	if err := runner.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("bot-worker: runner error: %v", err)
	}

	// pequena folga para shutdown gracioso
	time.Sleep(150 * time.Millisecond)
}
