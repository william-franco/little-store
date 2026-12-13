package handler

import (
	"fmt"
	"net/http"

	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/httputil"
	"github.com/william-franco/little-store-backend/internal/middleware"
	"github.com/william-franco/little-store-backend/internal/model"
	"github.com/william-franco/little-store-backend/internal/store"
)

// Referências de tipo usadas pelas anotações Swagger deste arquivo.
var (
	_ model.OrderSummary
	_ model.OrderDetail
)

// ListOrders godoc
// @Summary   Lista pedidos do usuário
// @Tags      Orders
// @Produce   json
// @Security  BearerAuth
// @Success   200 {array} model.OrderSummary
// @Failure   401
// @Router    /api/v1/orders [get]
func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	orders, err := h.store.ListOrders(r.Context(), userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, orders)
}

// GetOrder godoc
// @Summary   Detalhe de um pedido
// @Tags      Orders
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do pedido"
// @Success   200 {object} model.OrderDetail
// @Failure   404
// @Router    /api/v1/orders/{id} [get]
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	orderID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	order, err := h.store.OrderByID(r.Context(), userID, orderID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, order)
}

// Checkout godoc
// @Summary   Finaliza o carrinho e cria um pedido
// @Tags      Orders
// @Produce   json
// @Security  BearerAuth
// @Success   200 {object} model.OrderDetail
// @Failure   400 {object} httputil.ErrorBody
// @Router    /api/v1/orders/checkout [post]
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	order, err := h.store.Checkout(r.Context(), userID)
	if err == store.ErrNotFound {
		httputil.WriteError(w, http.StatusBadRequest, "Cart is empty.")
		return
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/orders/%d", order.ID))
	httputil.WriteJSON(w, http.StatusOK, order)
}
