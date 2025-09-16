// backend-chat/internal/di/message.go
package di

import (
	"context"
	"database/sql"

	"github.com/reangeline/go-financial-chat/backend-chat/config"
	message_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	rabbitmq "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/queue/rabbitmq"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/messages"
)

// InitializeMessage cria repos, producer (com confirms), usecases e retorna o handler + cleanup.
func InitializeMessage(db *sql.DB, hub contract_realtime.Hub, cfg config.Config) (*handler.MessageHandler, error) {
	// --- Repositórios ---
	msgRepo := repository.NewMessageRepository(db)
	rmRepo := repository.NewRoomRepository(db)

	// --- Rabbit Producer base ---
	ctx := context.Background()
	baseProd, err := rabbitmq.NewRabbitProducer(ctx, cfg.RabbitURI, cfg.RabbitExchange, cfg.RabbitExchangeKind, cfg.RabbitDurable)
	if err != nil {
		return nil, err
	}

	// Adaptador de alto nível para o comando /stock=
	stockPublisher := rabbitmq.NewStockCommandPublisher(baseProd, "bot.stock.command")

	// --- Usecases ---
	sendUC := message_usecase.NewSendMessageUseCase(
		msgRepo,
		rmRepo,
		stockPublisher,
	)
	listUC := message_usecase.NewListLastMessagesUseCase(msgRepo)

	// --- Handler (usa o mesmo Hub do WS) ---
	h := handler.NewMessageHandler(sendUC, listUC, hub)

	return h, nil
}
