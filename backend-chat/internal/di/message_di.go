// backend-chat/internal/di/message.go
package di

import (
	"context"
	"database/sql"

	"github.com/reangeline/go-financial-chat/backend-chat/config"
	message_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	user_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/user"

	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	rabbitmq "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/queue/rabbitmq"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/messages"
)

func InitializeMessage(db *sql.DB, hub contract_realtime.Hub, cfg config.Config) (*handler.MessageHandler, error) {

	msgRepo := repository.NewMessageRepository(db)
	rmRepo := repository.NewRoomRepository(db)
	userRepo := repository.NewUserRepository(db)

	ctx := context.Background()
	baseProd, err := rabbitmq.NewRabbitProducer(ctx, cfg.RabbitURI, cfg.RabbitExchange, cfg.RabbitExchangeKind, cfg.RabbitDurable)
	if err != nil {
		return nil, err
	}

	stockPublisher := rabbitmq.NewStockCommandPublisher(baseProd, "bot.stock.command")

	sendUC := message_usecase.NewSendMessageUseCase(
		msgRepo,
		rmRepo,
		stockPublisher,
	)
	listUC := message_usecase.NewListLastMessagesUseCase(msgRepo)

	userUC := user_usecase.NewFindUserByIdUseCase(userRepo)

	h := handler.NewMessageHandler(sendUC, listUC, hub, userUC)

	return h, nil
}
