package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/reangeline/go-financial-chat/internal/app/dto"
	contract_usecase "github.com/reangeline/go-financial-chat/internal/domain/contract/usecase/user"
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

	// Limita o tamanho do corpo (1MB é mais que suficiente)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var input dto.CreateUserInputDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: parseJSONErr(err)})
		return
	}

	// Validação mínima (o UC segue com validações de negócio)
	if strings.TrimSpace(input.UserName) == "" || strings.TrimSpace(input.Password) == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "username e password são obrigatórios"})
		return
	}

	u, err := h.createUserUseCase.Execute(input.UserName, input.Password)
	if err != nil {
		// TODO: se você tiver sentinelas (ex.: ErrUserNameAlreadyInUse), mapeie para 409 aqui.
		// if errors.Is(err, user_usecase.ErrUserNameAlreadyInUse) { writeJSON(w, http.StatusConflict, errorResponse{Error: "username já em uso"}); return }
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao criar usuário"})
		return
	}

	out := dto.CreateUserOutputDTO{
		ID:       u.ID(),
		UserName: u.UserName(),
	}

	w.Header().Set("Location", "/users/"+out.ID)
	writeJSON(w, http.StatusCreated, out)
}

func (h *UserHandler) FindByUserName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userName := strings.TrimSpace(r.URL.Query().Get("username"))
	if userName == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "username é obrigatório"})
		return
	}

	u, err := h.findUserByUserNameUseCase.Execute(userName)
	if err != nil {
		// TODO: se houver ErrNotFound no UC/repo, mapeie para 404 aqui:
		// if errors.Is(err, userrepo.ErrNotFound) { writeJSON(w, http.StatusNotFound, errorResponse{Error: "não encontrado"}); return }
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "erro ao buscar usuário"})
		return
	}

	// fallback: se o UC retornar "vazio" sem err, trate como 404
	if u.ID() == "" {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "não encontrado"})
		return
	}

	out := dto.CreateUserOutputDTO{
		ID:       u.ID(),
		UserName: u.UserName(),
	}
	writeJSON(w, http.StatusOK, out)
}

/* ---------- helpers ---------- */

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func parseJSONErr(err error) string {
	if errors.Is(err, io.EOF) {
		return "body vazio"
	}
	var se *json.SyntaxError
	if errors.As(err, &se) {
		return "json inválido (erro de sintaxe)"
	}
	var ue *json.UnmarshalTypeError
	if errors.As(err, &ue) {
		if ue.Field != "" {
			return "tipo inválido no campo " + ue.Field
		}
		return "tipo inválido"
	}
	return "json inválido"
}
