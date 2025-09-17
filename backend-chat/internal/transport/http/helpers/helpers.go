package helpers

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if v == nil {
		return
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v) // não chama WriteHeader de novo
}

func ParseJSONErr(err error) string {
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

func ClientIP(r *http.Request) string {
	// simples: usa RemoteAddr; se tiver proxy, leia X-Forwarded-For com parcimônia
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
