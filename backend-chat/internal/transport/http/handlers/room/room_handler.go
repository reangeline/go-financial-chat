package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"
	contract_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/room"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
)

type RoomHandler struct {
	findByRoomNameUseCase contract_usecase.FindByRoomNameUseCase
}

func NewRoomHandler(
	findByRoomNameUseCase contract_usecase.FindByRoomNameUseCase,
) *RoomHandler {
	return &RoomHandler{
		findByRoomNameUseCase: findByRoomNameUseCase,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *RoomHandler) FindByRoomName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	roomName := strings.TrimSpace(r.URL.Query().Get("roomname"))
	if roomName == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "roomname é obrigatório"})
		return
	}

	u, err := h.findByRoomNameUseCase.Execute(roomName)
	if err != nil {
		fmt.Println(err)
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao buscar usuário"})
		return
	}
	if u.ID() == "" {
		helpers.WriteJSON(w, http.StatusNotFound, errorResponse{Error: "não encontrado"})
		return
	}

	out := dto.RoomOutputDTO{
		ID:       u.ID(),
		RoomName: u.Name(),
	}
	helpers.WriteJSON(w, http.StatusOK, out)
}
