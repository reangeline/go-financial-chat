package di

import (
	"database/sql"

	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	ws "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/ws"
)

func InitializeWS(upgrader contract_realtime.Upgrader, hub contract_realtime.Hub, db *sql.DB) (*ws.WSHandler, error) {

	messageRepository := repository.NewMessageRepository(db)

	listMessage := contract.NewListLastMessagesUseCase(messageRepository)
	return ws.NewWSHandler(upgrader, hub, listMessage), nil
}
