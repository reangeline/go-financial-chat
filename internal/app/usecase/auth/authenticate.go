package auth_usecase

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	contract_auth "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
	contract_repo "github.com/reangeline/go-financial-chat/internal/domain/contract/repository/user"
	contract_sec "github.com/reangeline/go-financial-chat/internal/domain/contract/security"
	entity_user "github.com/reangeline/go-financial-chat/internal/domain/entity/user"

	"github.com/google/uuid"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Resultado da autenticação
type AuthResult struct {
	User             entity_user.User
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string // raw, entregue ao cliente (não persista)
	RefreshExpiresAt time.Time
	SessionID        string
}

type AuthenticateUserUseCase struct {
	repo     contract_repo.UserRepositoryInterface
	hasher   contract_sec.PasswordHasher
	tokens   contract_auth.TokenManager
	sessions contract_auth.SessionStore

	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewAuthenticateUserUseCase(
	repo contract_repo.UserRepositoryInterface,
	hasher contract_sec.PasswordHasher,
	tokens contract_auth.TokenManager,
	sessions contract_auth.SessionStore,
) *AuthenticateUserUseCase {
	return &AuthenticateUserUseCase{
		repo: repo, hasher: hasher, tokens: tokens, sessions: sessions,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}
}

func (uc *AuthenticateUserUseCase) Execute(username, plainPassword, userAgent, ip string, now time.Time) (AuthResult, error) {

	// 2) Buscar usuário
	u, err := uc.repo.FindByUserName(username)
	if err != nil {
		return AuthResult{}, err
	}
	if u.ID() == "" {
		// (opcional) dummy compare para equalizar timing
		_ = uc.hasher.Compare("x", "$2a$10$abcdefghijklmnopqrstuv") // hash dummy se usar bcrypt
		return AuthResult{}, ErrInvalidCredentials
	}

	// 3) Validar senha
	if err := uc.hasher.Compare(plainPassword, u.PassHash()); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	// 4) Criar sessão
	sid := uuid.NewString()

	// 5) Emitir tokens
	access, accessExp, err := uc.tokens.IssueAccessToken(u.ID(), sid, uc.AccessTTL, nil)
	if err != nil {
		return AuthResult{}, err
	}

	refresh, refreshExp, err := uc.tokens.IssueRefreshToken(u.ID(), sid, uc.RefreshTTL, nil)
	if err != nil {
		return AuthResult{}, err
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
		return AuthResult{}, err
	}

	return AuthResult{
		User:             u,
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     refresh,
		RefreshExpiresAt: refreshExp,
		SessionID:        sid,
	}, nil
}
