// backend-chat/internal/di/bot_result_consumer.go
package di

import (
	"context"
	"database/sql"
	"log"

	"github.com/reangeline/go-financial-chat/backend-chat/config"
	message_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	rabbitmq "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/queue/rabbitmq"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	queuehandlers "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/queue/handlers"
)

// InitializeBotResultConsumer cria o consumer de "bot.stock.result" e inicia o loop em goroutine.
func InitializeBotResultConsumer(db *sql.DB, hub contract_realtime.Hub, cfg config.Config) error {
	// Usecase para persistir mensagens do bot
	msgRepo := repository.NewMessageRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	createBotUC := message_usecase.NewCreateBotMessageUseCase(msgRepo, roomRepo)

	// Handler de domínio + adapter de fila
	inner := queuehandlers.NewBotResultHandler(createBotUC, hub)
	adapter := queuehandlers.NewBotResultAdapter(inner)

	// Consumer RabbitMQ
	ctx := context.Background()

	prefetch := 10
	// if cfg.RabbitPrefetch > 0 {
	// 	prefetch = cfg.RabbitPrefetch
	// }
	durable := true
	// if cfg.RabbitDurable == false {
	// 	durable = false
	// }

	consumer, err := rabbitmq.NewRabbitConsumer(
		ctx,
		cfg.RabbitURI,
		cfg.RabbitExchange,
		cfg.RabbitResultQueue, // ex.: "bot.stock.result.q"
		prefetch,
		durable,
	)

	if err != nil {
		return err
	}

	// Inicia o subscribe em background
	go func() {
		log.Printf("[chat] subscribing results queue=%s key=%s exchange=%s",
			cfg.RabbitResultQueue, cfg.RabbitResultBinding, cfg.RabbitExchange)

		if err := consumer.Subscribe(ctx, cfg.RabbitResultBinding /* ex.: "bot.stock.result" */, adapter); err != nil {
			log.Printf("result-consumer stopped: %v", err)
		}
	}()

	return nil
}
