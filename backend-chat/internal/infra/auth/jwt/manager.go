package provider_auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	contract "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
)

type JWTManager struct {
	issuer string
	secret []byte
}

func NewJWTManager(issuer, secret string) *JWTManager {
	return &JWTManager{issuer: issuer, secret: []byte(secret)}
}

func (m *JWTManager) IssueAccessToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error) {
	exp := time.Now().Add(ttl).UTC()
	claims := jwt.MapClaims{
		"iss": m.issuer,
		"sub": userID,
		"sid": sessionID,
		"iat": time.Now().UTC().Unix(),
		"exp": exp.Unix(),
		"typ": "access",
	}
	for k, v := range extra {
		claims[k] = v
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := t.SignedString(m.secret)
	return s, exp, err
}

func (m *JWTManager) IssueRefreshToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error) {
	exp := time.Now().Add(ttl).UTC()
	claims := jwt.MapClaims{
		"iss": m.issuer,
		"sub": userID,
		"sid": sessionID,
		"iat": time.Now().UTC().Unix(),
		"exp": exp.Unix(),
		"typ": "refresh",
	}
	for k, v := range extra {
		claims[k] = v
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := t.SignedString(m.secret)
	return s, exp, err
}

func (m *JWTManager) VerifyAccessToken(token string) (contract.Claims, error) {
	return m.verifyWithType(token, "access")
}

func (m *JWTManager) VerifyRefreshToken(token string) (contract.Claims, error) {
	return m.verifyWithType(token, "refresh")
}

func (m *JWTManager) verifyWithType(token, wantType string) (contract.Claims, error) {
	claims := jwt.MapClaims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithLeeway(30*time.Second), // tolerância
	)

	tok, err := parser.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil || !tok.Valid {
		return contract.Claims{}, fmt.Errorf("invalid token: %w", err)
	}

	// Se o emissor antigo não setou typ, aceite como "access" por padrão
	if wantType != "" {
		if typ, _ := claims["typ"].(string); typ != "" && typ != wantType {
			return contract.Claims{}, errors.New("wrong token type")
		}
	}

	sub, _ := claims["sub"].(string)
	sid, _ := claims["sid"].(string)
	iatUnix, _ := claims["iat"].(float64)
	expUnix, _ := claims["exp"].(float64)

	if strings.TrimSpace(sub) == "" {
		return contract.Claims{}, errors.New("missing sub")
	}

	return contract.Claims{
		Subject:   sub,
		SessionID: sid,
		IssuedAt:  time.Unix(int64(iatUnix), 0).UTC(),
		ExpiresAt: time.Unix(int64(expUnix), 0).UTC(),
	}, nil
}
