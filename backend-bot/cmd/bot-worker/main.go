package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	cfgpkg "github.com/reangeline/go-financial-chat/backend-bot/config"

	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/queue"

	bot "github.com/reangeline/go-financial-chat/backend-bot/internal/infra/bot"
	idemredis "github.com/reangeline/go-financial-chat/backend-bot/internal/infra/idempotency/redis"
	rabbit "github.com/reangeline/go-financial-chat/backend-bot/internal/infra/queue/rabbitmq"
	stooq "github.com/reangeline/go-financial-chat/backend-bot/internal/infra/quote/stooq"

	"github.com/redis/go-redis/v9"
)

// handler que adapta Delivery -> StockProcessor
type stockCommandHandler struct {
	processor *bot.StockProcessor
	responder bot.BotResponder
	botUserID string
}

func (h *stockCommandHandler) Handle(ctx context.Context, d contract_queue.Delivery) (ack bool, requeue bool, err error) {
	log.Printf("[handler] id=%s key=%s len=%d", d.ID(), d.Key(), len(d.Body()))

	// 1) Parse
	var job contract_job.StockCommandJob
	if uerr := json.Unmarshal(d.Body(), &job); uerr != nil {
		log.Printf("[handler] invalid payload id=%s err=%v → drop", d.ID(), uerr)
		// payload inválido: descarta sem requeue
		return false, false, uerr
	}

	// 2) Processa
	ack, requeue, err = h.processor.Process(ctx, job)

	// 3) Fallback opcional: avisa usuário no chat em caso de erro
	if err != nil {
		fallback := fmt.Sprintf("⚠️ Não consegui processar sua requisição para %s agora. Tente novamente mais tarde.", job.Ticker)
		if rerr := h.responder.Respond(ctx, job.RoomID, h.botUserID, job.OriginalMessageID, fallback, job.Ticker); rerr != nil {
			log.Printf("[handler] fallback publish error id=%s err=%v", d.ID(), rerr)
		}
	}

	log.Printf("[handler] id=%s decision ack=%v requeue=%v err=%v", d.ID(), ack, requeue, err)
	return
}

func main() {
	// ---------- config ----------
	cfg := cfgpkg.Load()

	// ---------- shutdown ctx ----------
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// ---------- Redis (idempotência) ----------
	dbIdx := 0
	if cfg.RedisDB != "" {
		if n, err := strconv.Atoi(cfg.RedisDB); err == nil {
			dbIdx = n
		}
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       dbIdx,
	})

	fmt.Println(cfg.RedisAddr, cfg.RedisPassword)
	// idem := idemredis.NewStore(rdb, "idem")
	idem := idemredis.NewRedisIdemStore(rdb, "idem")
	// if err != nil {
	// 	log.Fatalf("redis idem: %v", err)
	// }

	// ---------- Publisher de RESULTADO (bot -> chat) ----------
	pub, err := rabbit.NewRabbitPublisher(cfg.RabbitURI, cfg.RabbitExchange)
	if err != nil {
		log.Fatalf("[bot] publisher: %v", err)
	}
	defer func() { _ = pub.Close() }()

	// ---------- Provider de cotação ----------
	quotes := stooq.NewProvider(cfg.StooqBaseURL, nil)

	// ---------- Responder (Rabbit) ----------
	resp := bot.NewRabbitResponder(pub)

	// ---------- Processor ----------
	processor := bot.NewStockProcessor(quotes, idem, resp, cfg.BotUserID)

	h := &stockCommandHandler{
		processor: processor,
		responder: resp,
		botUserID: cfg.BotUserID,
	}

	// ---------- Consumer (comando: bot.stock.command) ----------
	consumer, err := rabbit.NewRabbitConsumer(
		rootCtx,
		cfg.RabbitURI,
		cfg.RabbitExchange,
		cfg.RabbitQueue,    // ex.: "bot.stock.command.q"
		cfg.RabbitPrefetch, // ex.: 10
		cfg.RabbitDurable,  // ex.: true
	)
	if err != nil {
		log.Fatalf("[bot] consumer: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = consumer.Close(shutdownCtx)
	}()

	// ---------- Subscribe ----------
	// h = &stockCommandHandler{
	// 	processor: processor,
	// 	responder: resp,         // injeta o RabbitResponder criado no main
	// 	botUserID: cfg.BotUserID, // injeta o ID do bot vindo do config/env
	// }
	go func() {
		log.Printf("[bot] iniciando subscribe queue=%s key=%s exchange=%s", cfg.RabbitQueue, contract_job.TopicStockCommand, cfg.RabbitExchange)

		if err := consumer.Subscribe(rootCtx, contract_job.TopicStockCommand, h); err != nil {
			log.Printf("[bot] subscribe stopped: %v", err)
			stop()
		}
	}()

	log.Printf("✅ bot-worker up | exchange=%s queue=%s key=%s",
		cfg.RabbitExchange, cfg.RabbitQueue, contract_job.TopicStockCommand)

	<-rootCtx.Done()
	log.Printf("🛑 shutting down bot-worker...")
}
