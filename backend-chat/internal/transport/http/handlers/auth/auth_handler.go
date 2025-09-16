package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"

	contract_auth "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/auth"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
)

type AuthHandlers struct {
	authenticateService contract_auth.AuthenticateService
}

func NewAuthHandlers(authenticateService contract_auth.AuthenticateService) *AuthHandlers {
	return &AuthHandlers{authenticateService: authenticateService}
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginInputDTO

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "username e password obrigatórios"})
		return
	}

	res, err := h.authenticateService.Login(
		req.Username, req.Password,
		r.UserAgent(), helpers.ClientIP(r),
		time.Now(),
	)

	if err != nil {

		fmt.Println("erro ao autenticar:", err)

		if err == contract_auth.ErrInvalidCredentials {
			helpers.WriteJSON(w, http.StatusUnauthorized, errorResponse{Error: "credenciais inválidas"})
			return
		}
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao autenticar"})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, dto.LoginOutputDTO{
		UserName:         res.UserName,
		AccessToken:      res.AccessToken,
		AccessExpiresAt:  res.AccessExpiresAt,
		RefreshToken:     res.RefreshToken,     // considere usar cookie HttpOnly
		RefreshExpiresAt: res.RefreshExpiresAt, // opcional
		SessionID:        res.SessionID,
	})
}
