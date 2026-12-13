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

type addCartItemRequest struct {
	ProductID int64 `json:"productId"`
	Quantity  int   `json:"quantity"`
}

type updateCartItemRequest struct {
	Quantity int `json:"quantity"`
}

// GetCart godoc
// @Summary   Carrinho do usuário autenticado
// @Tags      Cart
// @Produce   json
// @Security  BearerAuth
// @Success   200 {object} model.Cart
// @Failure   401
// @Router    /api/v1/cart [get]
func (h *Handler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	items, err := h.store.ListCart(r.Context(), userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var total float64
	for _, it := range items {
		total += it.LineTotal
	}
	httputil.WriteJSON(w, http.StatusOK, model.Cart{Items: items, Total: total})
}

// AddCartItem godoc
// @Summary   Adiciona produto ao carrinho (soma quantidade se já existir)
// @Tags      Cart
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     body body addCartItemRequest true "Item"
// @Success   201 {object} model.CartItem
// @Failure   400 {object} httputil.ErrorBody
// @Failure   404 {object} httputil.ErrorBody
// @Router    /api/v1/cart/items [post]
func (h *Handler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	var req addCartItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Quantity <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "Quantity must be greater than zero.")
		return
	}
	ctx := r.Context()
	if _, err := h.store.ProductByID(ctx, req.ProductID); err != nil {
		if err == store.ErrNotFound {
			httputil.WriteError(w, http.StatusNotFound, "Product not found.")
			return
		}
		writeStoreError(w, err)
		return
	}
	if err := h.store.AddCartItem(ctx, userID, req.ProductID, req.Quantity); err != nil {
		writeStoreError(w, err)
		return
	}
	itemID, err := h.store.CartItemIDByProduct(ctx, userID, req.ProductID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	item, err := h.store.CartItemByID(ctx, userID, itemID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/cart/items/%d", item.ID))
	httputil.WriteJSON(w, http.StatusCreated, item)
}

// UpdateCartItem godoc
// @Summary   Atualiza a quantidade de um item do carrinho
// @Tags      Cart
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID do item"
// @Param     body body updateCartItemRequest true "Quantidade"
// @Success   200 {object} model.CartItem
// @Failure   400 {object} httputil.ErrorBody
// @Failure   404
// @Router    /api/v1/cart/items/{id} [put]
func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	itemID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var req updateCartItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Quantity <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "Quantity must be greater than zero.")
		return
	}
	ctx := r.Context()
	if err := h.store.UpdateCartItemQuantity(ctx, userID, itemID, req.Quantity); err != nil {
		writeStoreError(w, err)
		return
	}
	item, err := h.store.CartItemByID(ctx, userID, itemID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// RemoveCartItem godoc
// @Summary   Remove um item do carrinho
// @Tags      Cart
// @Security  BearerAuth
// @Param     id path int true "ID do item"
// @Success   204
// @Failure   404
// @Router    /api/v1/cart/items/{id} [delete]
func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	itemID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteCartItem(r.Context(), userID, itemID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ClearCart godoc
// @Summary   Esvazia o carrinho
// @Tags      Cart
// @Security  BearerAuth
// @Success   204
// @Failure   401
// @Router    /api/v1/cart [delete]
func (h *Handler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	if err := h.store.ClearCart(r.Context(), userID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
