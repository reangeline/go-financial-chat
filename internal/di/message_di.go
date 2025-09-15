package di

import (
	"database/sql"

	message_usecase "github.com/reangeline/go-financial-chat/internal/app/usecase/message"
	contract_realtime "github.com/reangeline/go-financial-chat/internal/domain/contract/realtime"
	repository "github.com/reangeline/go-financial-chat/internal/infra/repository/postgres"
	handler "github.com/reangeline/go-financial-chat/internal/transport/http/handlers/messages"
)

func InitializeMessage(db *sql.DB, hub contract_realtime.Hub) (*handler.MessageHandler, error) {
	msgRepo := repository.NewMessageRepository(db)
	rmRepo := repository.NewRoomRepository(db)

	sendUC := message_usecase.NewSendMessageUseCase(msgRepo, rmRepo)
	listUC := message_usecase.NewListLastMessagesUseCase(msgRepo)

	h := handler.NewMessageHandler(sendUC, listUC, hub)
	return h, nil
}
