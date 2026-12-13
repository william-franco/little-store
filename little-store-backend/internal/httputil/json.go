// Package httputil reúne helpers de resposta JSON e de erro.
package httputil

import (
	"encoding/json"
	"net/http"
)

// ErrorBody é o formato de erro usado pelo contrato (`{"message": "..."}`).
type ErrorBody struct {
	Message string `json:"message"`
}

// WriteJSON envia uma resposta JSON com o status informado.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError envia `{"message": msg}` com o status informado.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, ErrorBody{Message: msg})
}

// DecodeJSON lê o corpo JSON. Em caso de erro responde 400 e retorna false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid JSON body.")
		return false
	}
	return true
}
