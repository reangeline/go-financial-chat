package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/reangeline/go-financial-chat/backend-chat/internal/app/dto"
	contract_usecase "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/usecase/user"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/helpers"
)

type UserHandler struct {
	createUserUseCase         contract_usecase.CreateUserUseCase
	findUserByUserNameUseCase contract_usecase.FindUserByUserNameUseCase
}

func NewUserHandler(
	createUserUseCase contract_usecase.CreateUserUseCase,
	findUserByUserNameUseCase contract_usecase.FindUserByUserNameUseCase,
) *UserHandler {
	return &UserHandler{
		createUserUseCase:         createUserUseCase,
		findUserByUserNameUseCase: findUserByUserNameUseCase,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var input dto.CreateUserInputDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: helpers.ParseJSONErr(err)})
		return
	}

	if strings.TrimSpace(input.UserName) == "" || strings.TrimSpace(input.Password) == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "username e password são obrigatórios"})
		return
	}

	u, err := h.createUserUseCase.Execute(input.UserName, input.Password)
	if err != nil {
		fmt.Println(err)
		// TODO: se você tiver sentinelas (ex.: ErrUserNameAlreadyInUse), mapeie para 409 aqui.
		// if errors.Is(err, user_usecase.ErrUserNameAlreadyInUse) { helpers.WriteJSON(w, http.StatusConflict, errorResponse{Error: "username já em uso"}); return }
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao criar usuário"})
		return
	}

	out := dto.CreateUserOutputDTO{
		ID:       u.ID(),
		UserName: u.UserName(),
	}

	w.Header().Set("Location", "/users/"+out.ID)
	helpers.WriteJSON(w, http.StatusCreated, out)
}

func (h *UserHandler) FindByUserName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userName := strings.TrimSpace(r.URL.Query().Get("username"))
	if userName == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "username é obrigatório"})
		return
	}

	u, err := h.findUserByUserNameUseCase.Execute(userName)
	if err != nil {
		fmt.Println(err)
		// TODO: se houver ErrNotFound no UC/repo, mapeie para 404 aqui:
		// if errors.Is(err, userrepo.ErrNotFound) { helpers.WriteJSON(w, http.StatusNotFound, errorResponse{Error: "não encontrado"}); return }
		helpers.WriteJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao buscar usuário"})
		return
	}

	// fallback: se o UC retornar "vazio" sem err, trate como 404
	if u.ID() == "" {
		helpers.WriteJSON(w, http.StatusNotFound, errorResponse{Error: "não encontrado"})
		return
	}

	out := dto.CreateUserOutputDTO{
		ID:       u.ID(),
		UserName: u.UserName(),
	}
	helpers.WriteJSON(w, http.StatusOK, out)
}
