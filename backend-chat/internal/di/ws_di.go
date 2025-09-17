package di

import (
	"database/sql"

	"github.com/reangeline/go-financial-chat/backend-chat/config"
	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/app/usecase/message"
	contract_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/realtime"
	provider_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/auth/jwt"
	repository "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/repository/postgres"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/handlers/ws"
)

func InitializeWS(upgrader contract_realtime.Upgrader, hub contract_realtime.Hub, db *sql.DB, cfg config.Config) (*ws.WSHandler, error) {

	messageRepository := repository.NewMessageRepository(db)

	listMessage := contract.NewListLastMessagesUseCase(messageRepository)
	jwtMgr := provider_auth.NewJWTManager(cfg.AuthIssuer, cfg.SecretJWT)

	tokenValidator := ws.NewJWTAccessValidator(jwtMgr)

	return ws.NewWSHandler(upgrader, hub, listMessage, tokenValidator), nil
}
