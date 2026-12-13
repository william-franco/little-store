package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/little-store-backend/internal/httputil"
	"github.com/william-franco/little-store-backend/internal/model"
)

// Referências de tipo usadas pelas anotações Swagger deste arquivo.
var (
	_ model.Product
)

type productRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Price       float64 `json:"price"`
}

// ListProducts godoc
// @Summary   Lista produtos (busca opcional por nome ou descrição)
// @Tags      Products
// @Produce   json
// @Security  BearerAuth
// @Param     search query string false "Termo de busca"
// @Success   200 {array} model.Product
// @Failure   401
// @Router    /api/v1/products [get]
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.store.ListProducts(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, products)
}

// GetProduct godoc
// @Summary   Detalhe de um produto
// @Tags      Products
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do produto"
// @Success   200 {object} model.Product
// @Failure   404
// @Router    /api/v1/products/{id} [get]
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	product, err := h.store.ProductByID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, product)
}

// CreateProduct godoc
// @Summary   Cria um produto
// @Tags      Products
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     body body productRequest true "Produto"
// @Success   201 {object} model.Product
// @Failure   400 {object} httputil.ErrorBody
// @Router    /api/v1/products [post]
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Name) {
		httputil.WriteError(w, http.StatusBadRequest, "Name is required.")
		return
	}
	product, err := h.store.CreateProduct(r.Context(), strings.TrimSpace(req.Name), trimPtr(req.Description), req.Price)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/products/%d", product.ID))
	httputil.WriteJSON(w, http.StatusCreated, product)
}

// UpdateProduct godoc
// @Summary   Atualiza um produto
// @Tags      Products
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do produto"
// @Param     body body productRequest true "Produto"
// @Success   200 {object} model.Product
// @Failure   400 {object} httputil.ErrorBody
// @Failure   404
// @Router    /api/v1/products/{id} [put]
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var req productRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Name) {
		httputil.WriteError(w, http.StatusBadRequest, "Name is required.")
		return
	}
	product, err := h.store.UpdateProduct(r.Context(), id, strings.TrimSpace(req.Name), trimPtr(req.Description), req.Price)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, product)
}

// DeleteProduct godoc
// @Summary   Remove um produto
// @Tags      Products
// @Security  BearerAuth
// @Param     id path int true "ID do produto"
// @Success   204
// @Failure   404
// @Router    /api/v1/products/{id} [delete]
func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteProduct(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseID lê um parâmetro numérico da rota. Valor inválido responde 404 (como a rota .NET com :int).
func parseID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return 0, false
	}
	return id, true
}

func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
