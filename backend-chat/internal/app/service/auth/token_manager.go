package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"
)

type tokenManager struct {
	secretKey string
}

func NewTokenManager(secretKey string) auth.TokenManager {
	return &tokenManager{secretKey: secretKey}
}

func (tm *tokenManager) IssueAccessToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error) {
	expirationTime := time.Now().Add(ttl)
	claims := jwt.MapClaims{
		"sub": userID,
		"sid": sessionID,
		"exp": expirationTime.Unix(),
		"iat": time.Now().Unix(),
	}

	// Add extra claims if provided
	for k, v := range extra {
		claims[k] = v
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(tm.secretKey))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expirationTime, nil
}

func (tm *tokenManager) VerifyAccessToken(tokenString string) (auth.Claims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(tm.secretKey), nil
	})

	if err != nil {
		return auth.Claims{}, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return auth.Claims{
			Subject:   claims["sub"].(string),
			SessionID: claims["sid"].(string),
			ExpiresAt: time.Unix(int64(claims["exp"].(float64)), 0),
			IssuedAt:  time.Unix(int64(claims["iat"].(float64)), 0),
		}, nil
	}

	return auth.Claims{}, errors.New("invalid token")
}

func (tm *tokenManager) IssueRefreshToken(userID, sessionID string, ttl time.Duration, extra map[string]any) (string, time.Time, error) {
	// Similar to IssueAccessToken, but you can differentiate claims if needed
	return tm.IssueAccessToken(userID, sessionID, ttl, extra)
}

func (tm *tokenManager) VerifyRefreshToken(tokenString string) (auth.Claims, error) {
	// Similar to VerifyAccessToken, but you can differentiate logic if needed
	return tm.VerifyAccessToken(tokenString)
}
