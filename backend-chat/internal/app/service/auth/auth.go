package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	dto "github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"

	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
	contract_repo "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/repository/user"

	"github.com/google/uuid"
)

type Clock interface{ Now() time.Time }
type IDGenerator interface{ NewID() string }

type AuthenticateService struct {
	repo     contract_repo.UserRepositoryInterface
	hasher   contract_auth.PasswordHasher
	tokens   contract_auth.TokenManager
	sessions contract_auth.SessionStore

	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewAuthenticateService(
	repo contract_repo.UserRepositoryInterface,
	hasher contract_auth.PasswordHasher,
	tokens contract_auth.TokenManager,
	sessions contract_auth.SessionStore,
) *AuthenticateService {
	return &AuthenticateService{
		repo: repo, hasher: hasher, tokens: tokens, sessions: sessions,
		AccessTTL:  60 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}
}

func (uc *AuthenticateService) Login(username, plainPassword, userAgent, ip string, now time.Time) (dto.LoginOutputDTO, error) {

	// 2) Buscar usuário
	u, err := uc.repo.FindByUserName(username)
	if err != nil {
		return dto.LoginOutputDTO{}, err
	}
	if u.ID() == "" {
		// (opcional) dummy compare para equalizar timing
		_ = uc.hasher.Compare("x", "$2a$10$abcdefghijklmnopqrstuv") // hash dummy se usar bcrypt
		return dto.LoginOutputDTO{}, contract_auth.ErrInvalidCredentials
	}

	// 3) Validar senha
	if err := uc.hasher.Compare(plainPassword, u.PassHash()); err != nil {
		return dto.LoginOutputDTO{}, contract_auth.ErrInvalidCredentials
	}

	// 4) Criar sessão
	sid := uuid.NewString()

	// 5) Emitir tokens
	access, accessExp, err := uc.tokens.IssueAccessToken(u.ID(), sid, uc.AccessTTL, nil)
	if err != nil {
		return dto.LoginOutputDTO{}, err
	}

	refresh, refreshExp, err := uc.tokens.IssueRefreshToken(u.ID(), sid, uc.RefreshTTL, nil)
	if err != nil {
		return dto.LoginOutputDTO{}, err
	}

	// 6) Persistir sessão com hash do refresh
	h := sha256.Sum256([]byte(refresh))
	sess := contract_auth.Session{
		ID:          sid,
		IDUser:      u.ID(),
		RefreshHash: hex.EncodeToString(h[:]),
		ExpiresAt:   refreshExp,
		CreatedAt:   now.UTC(),
		LastUsedAt:  now.UTC(),
		UserAgent:   userAgent,
		IP:          ip,
	}
	if err := uc.sessions.Create(sess); err != nil {
		return dto.LoginOutputDTO{}, err
	}

	return dto.LoginOutputDTO{
		UserName:         u.UserName(),
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     refresh,
		RefreshExpiresAt: refreshExp,
		SessionID:        sid,
	}, nil
}
