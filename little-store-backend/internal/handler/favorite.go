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

// Referência de tipo usada pelas anotações Swagger deste arquivo.
var _ model.Product

type addFavoriteRequest struct {
	ProductID int64 `json:"productId"`
}

// ListFavorites godoc
// @Summary   Lista produtos favoritos
// @Tags      Favorites
// @Produce   json
// @Security  BearerAuth
// @Success   200 {array} model.Product
// @Failure   401
// @Router    /api/v1/favorites [get]
func (h *Handler) ListFavorites(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	products, err := h.store.ListFavorites(r.Context(), userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, products)
}

// CheckFavorite godoc
// @Summary   Verifica se o produto é favorito
// @Tags      Favorites
// @Produce   json
// @Security  BearerAuth
// @Param     productId path int true "ID do produto"
// @Success   200 {object} map[string]bool
// @Failure   401
// @Router    /api/v1/favorites/{productId} [get]
func (h *Handler) CheckFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	productID, ok := parseID(w, r, "productId")
	if !ok {
		return
	}
	isFav, err := h.store.IsFavorite(r.Context(), userID, productID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"isFavorite": isFav})
}

// AddFavorite godoc
// @Summary   Adiciona produto aos favoritos
// @Tags      Favorites
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     body body addFavoriteRequest true "Produto"
// @Success   201 {object} model.Product
// @Failure   404 {object} httputil.ErrorBody
// @Failure   409 {object} httputil.ErrorBody
// @Router    /api/v1/favorites [post]
func (h *Handler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	var req addFavoriteRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ctx := r.Context()
	product, err := h.store.ProductByID(ctx, req.ProductID)
	if err != nil {
		if err == store.ErrNotFound {
			httputil.WriteError(w, http.StatusNotFound, "Product not found.")
			return
		}
		writeStoreError(w, err)
		return
	}
	if err := h.store.AddFavorite(ctx, userID, req.ProductID); err != nil {
		if err == store.ErrConflict {
			httputil.WriteError(w, http.StatusConflict, "Product already in favorites.")
			return
		}
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/favorites/%d", req.ProductID))
	httputil.WriteJSON(w, http.StatusCreated, product)
}

// RemoveFavorite godoc
// @Summary   Remove produto dos favoritos
// @Tags      Favorites
// @Security  BearerAuth
// @Param     productId path int true "ID do produto"
// @Success   204
// @Failure   404
// @Router    /api/v1/favorites/{productId} [delete]
func (h *Handler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	productID, ok := parseID(w, r, "productId")
	if !ok {
		return
	}
	if err := h.store.RemoveFavorite(r.Context(), userID, productID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
