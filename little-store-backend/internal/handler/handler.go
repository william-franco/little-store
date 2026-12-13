// Package handler implementa os endpoints HTTP do LittleStore.
package handler

import (
	"errors"
	"net/http"

	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/httputil"
	"github.com/william-franco/little-store-backend/internal/store"
)

// Handler agrupa as dependências dos endpoints.
type Handler struct {
	store  *store.Store
	tokens *auth.Tokens
}

// New cria os handlers.
func New(s *store.Store, tokens *auth.Tokens) *Handler {
	return &Handler{store: s, tokens: tokens}
}

// Health godoc
// @Summary   Health check
// @Tags      Health
// @Produce   json
// @Success   200 {object} map[string]string
// @Router    /health [get]
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeStoreError converte erros do store em respostas HTTP padronizadas.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, store.ErrConflict):
		httputil.WriteError(w, http.StatusConflict, "Conflict.")
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "Internal server error.")
	}
}
