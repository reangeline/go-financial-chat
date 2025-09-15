package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	ctxUserIDKey    ctxKey = "auth_user_id"
	ctxSessionIDKey ctxKey = "auth_session_id"
)

// Claims: exp, iat (Registered), sub (user id), sid (session id)
type jwtClaims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func AuthJWT(hmacSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1) Tenta Authorization: Bearer <token>
			raw := strings.TrimSpace(r.Header.Get("Authorization"))

			var tokenStr string
			if strings.HasPrefix(strings.ToLower(raw), "bearer ") {
				tokenStr = strings.TrimSpace(raw[7:])
			}

			// 2) Fallback: cookie "access_token"
			if tokenStr == "" {
				if c, err := r.Cookie("access_token"); err == nil && c != nil {
					tokenStr = strings.TrimSpace(c.Value)
				}
			}

			// 3) Fallback: query "?access_token="
			if tokenStr == "" {
				tokenStr = strings.TrimSpace(r.URL.Query().Get("access_token"))
			}

			if tokenStr == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			claims := &jwtClaims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				// força HS256 (igual ao seu AccessToken)
				if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
					return nil, errors.New("unexpected signing method")
				}
				return hmacSecret, nil
			})
			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			userID := strings.TrimSpace(claims.Subject)      // "sub"
			sessionID := strings.TrimSpace(claims.SessionID) // "sid"
			if userID == "" {
				http.Error(w, "invalid token: missing sub", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), ctxUserIDKey, userID)
			ctx = context.WithValue(ctx, ctxSessionIDKey, sessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Helpers para usar nos handlers
func UserIDFromContext(r *http.Request) string {
	if v := r.Context().Value(ctxUserIDKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func SessionIDFromContext(r *http.Request) string {
	if v := r.Context().Value(ctxSessionIDKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
