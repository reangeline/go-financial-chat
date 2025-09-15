// internal/di/message.go
package di

import (
	"context"
	"database/sql"

	message_usecase "github.com/reangeline/go-financial-chat/internal/app/usecase/message"
	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"
	contract_realtime "github.com/reangeline/go-financial-chat/internal/domain/contract/realtime"
	bot "github.com/reangeline/go-financial-chat/internal/infra/bot"
	rabbitmq "github.com/reangeline/go-financial-chat/internal/infra/queue/rabbitmq"
	repository "github.com/reangeline/go-financial-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/internal/transport/http/handlers/messages"

	"github.com/reangeline/go-financial-chat/config"
)

func InitializeMessage(db *sql.DB, hub contract_realtime.Hub, cfg config.Config) (*handler.MessageHandler, error) {
	// Repositórios
	msgRepo := repository.NewMessageRepository(db)
	rmRepo := repository.NewRoomRepository(db)

	// Detector de comando (/stock=...)
	detector := bot.NewStockCommandDetector()

	// Producer RabbitMQ + dispatcher do bot
	// Espera-se que cfg tenha: RabbitURI, RabbitExchange, RabbitExchangeKind, RabbitDurable
	ctx := context.Background()
	prod, err := rabbitmq.NewRabbitProducer(ctx, cfg.RabbitURI, cfg.RabbitExchange, cfg.RabbitExchangeKind, cfg.RabbitDurable)
	if err != nil {
		return nil, err
	}
	// Obs.: guarde 'prod' para fechar no shutdown do app (prod.Close(ctx))

	dispatcher := bot.NewQueueBotDispatcher(prod, contract_job.TopicStockCommand)

	// Usecases
	sendUC := message_usecase.NewSendMessageUseCase(
		msgRepo,
		rmRepo,
		message_usecase.WithCommandDetector(detector),
		message_usecase.WithBotDispatcher(dispatcher),
	)
	listUC := message_usecase.NewListLastMessagesUseCase(msgRepo)

	// Handler (injeta o MESMO hub usado no WS)
	h := handler.NewMessageHandler(sendUC, listUC, hub)
	return h, nil
}
