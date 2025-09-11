package auth_usecase

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	contract_auth "github.com/reangeline/go-financial-chat/internal/domain/contract/auth"
)

var (
	ErrInvalidRefresh = errors.New("invalid refresh token")
)

type RefreshResult struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string // novo (rotaçao)
	RefreshExpiresAt time.Time
	SessionID        string
	IDUser           string
}

type RefreshTokenUseCase struct {
	tokens   contract_auth.TokenManagerInterface
	sessions contract_auth.SessionStoreInterface

	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewRefreshTokenUseCase(tokens contract_auth.TokenManagerInterface, sessions contract_auth.SessionStoreInterface) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		tokens: tokens, sessions: sessions,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	}
}

func (uc *RefreshTokenUseCase) Execute(refreshRaw string, now time.Time) (RefreshResult, error) {
	// 1) Verificar token
	cl, err := uc.tokens.VerifyRefreshToken(refreshRaw)
	if err != nil {
		return RefreshResult{}, ErrInvalidRefresh
	}
	// exp/iat já verificados pelo token manager

	// 2) Carregar sessão
	sess, err := uc.sessions.Get(cl.SessionID)
	if err != nil || sess.ID == "" {
		return RefreshResult{}, ErrInvalidRefresh
	}
	if sess.RevokedAt != nil || now.UTC().After(sess.ExpiresAt) {
		return RefreshResult{}, ErrInvalidRefresh
	}

	// 3) Checar hash do refresh
	h := sha256.Sum256([]byte(refreshRaw))
	if hex.EncodeToString(h[:]) != sess.RefreshHash {
		return RefreshResult{}, ErrInvalidRefresh
	}

	// 4) Emitir novos tokens (rotação do refresh)
	access, accessExp, err := uc.tokens.IssueAccessToken(sess.IDUser, sess.ID, uc.AccessTTL, nil)
	if err != nil {
		return RefreshResult{}, err
	}

	newRefresh, newRefreshExp, err := uc.tokens.IssueRefreshToken(sess.IDUser, sess.ID, uc.RefreshTTL, nil)
	if err != nil {
		return RefreshResult{}, err
	}

	// 5) Atualizar sessão: novo hash + last used + nova expiração
	nh := sha256.Sum256([]byte(newRefresh))
	sess.RefreshHash = hex.EncodeToString(nh[:])
	sess.LastUsedAt = now.UTC()
	sess.ExpiresAt = newRefreshExp
	if err := uc.sessions.Update(sess); err != nil {
		return RefreshResult{}, err
	}

	return RefreshResult{
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     newRefresh,
		RefreshExpiresAt: newRefreshExp,
		SessionID:        sess.ID,
		IDUser:           sess.IDUser,
	}, nil
}
