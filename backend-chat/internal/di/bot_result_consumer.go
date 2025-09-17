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

func InitializeBotResultConsumer(db *sql.DB, hub contract_realtime.Hub, cfg config.Config) error {

	msgRepo := repository.NewMessageRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	createBotUC := message_usecase.NewCreateBotMessageUseCase(msgRepo, roomRepo)

	inner := queuehandlers.NewBotResultHandler(createBotUC, hub)
	adapter := queuehandlers.NewBotResultAdapter(inner)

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
		cfg.RabbitResultQueue,
		prefetch,
		durable,
	)

	if err != nil {
		return err
	}

	go func() {
		if err := consumer.Subscribe(ctx, cfg.RabbitResultBinding, adapter); err != nil {
			log.Printf("result-consumer stopped: %v", err)
		}
	}()

	return nil
}
