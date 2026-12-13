package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/httputil"
	"github.com/william-franco/little-store-backend/internal/middleware"
	"github.com/william-franco/little-store-backend/internal/model"
	"github.com/william-franco/little-store-backend/internal/store"
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Register godoc
// @Summary   Cria conta e retorna tokens
// @Tags      Auth
// @Accept    json
// @Produce   json
// @Param     body body registerRequest true "Dados do usuário"
// @Success   200 {object} model.AuthResponse
// @Failure   400 {object} httputil.ErrorBody
// @Failure   409 {object} httputil.ErrorBody
// @Router    /api/v1/auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Name) || isBlank(req.Email) || isBlank(req.Password) {
		httputil.WriteError(w, http.StatusBadRequest, "Name, email and password are required.")
		return
	}

	ctx := r.Context()
	email := normalizeEmail(req.Email)
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	user, err := h.store.CreateUser(ctx, strings.TrimSpace(req.Name), email, hash)
	if err != nil {
		if err == store.ErrConflict {
			httputil.WriteError(w, http.StatusConflict, "Email already registered.")
			return
		}
		writeStoreError(w, err)
		return
	}
	h.respondWithTokens(w, r, user)
}

// Login godoc
// @Summary   Autentica e retorna tokens
// @Tags      Auth
// @Accept    json
// @Produce   json
// @Param     body body loginRequest true "Credenciais"
// @Success   200 {object} model.AuthResponse
// @Failure   400 {object} httputil.ErrorBody
// @Failure   401
// @Router    /api/v1/auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Email) || isBlank(req.Password) {
		httputil.WriteError(w, http.StatusBadRequest, "Email and password are required.")
		return
	}
	user, err := h.store.UserByEmail(r.Context(), normalizeEmail(req.Email))
	if err != nil || !auth.CheckPassword(user.Password, req.Password) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	h.respondWithTokens(w, r, user)
}

// Refresh godoc
// @Summary   Rotaciona o refresh token
// @Tags      Auth
// @Accept    json
// @Produce   json
// @Param     body body refreshRequest true "Refresh token"
// @Success   200 {object} model.TokenResponse
// @Failure   400 {object} httputil.ErrorBody
// @Failure   401
// @Router    /api/v1/auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.RefreshToken) {
		httputil.WriteError(w, http.StatusBadRequest, "Refresh token is required.")
		return
	}
	ctx := r.Context()
	rec, err := h.store.ActiveRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	user, err := h.store.UserByID(ctx, rec.UserID)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err := h.store.RevokeRefreshToken(ctx, req.RefreshToken); err != nil {
		writeStoreError(w, err)
		return
	}
	access, refresh, err := h.issueTokens(ctx, user)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, model.TokenResponse{AccessToken: access, RefreshToken: refresh})
}

// Logout godoc
// @Summary   Revoga o refresh token
// @Tags      Auth
// @Accept    json
// @Param     body body refreshRequest true "Refresh token"
// @Success   204
// @Failure   400 {object} httputil.ErrorBody
// @Router    /api/v1/auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.RefreshToken) {
		httputil.WriteError(w, http.StatusBadRequest, "Refresh token is required.")
		return
	}
	if err := h.store.RevokeRefreshToken(r.Context(), req.RefreshToken); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Me godoc
// @Summary   Perfil do usuário autenticado
// @Tags      Auth
// @Produce   json
// @Security  BearerAuth
// @Success   200 {object} model.User
// @Failure   401
// @Router    /api/v1/auth/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	user, err := h.store.UserByID(r.Context(), userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *Handler) respondWithTokens(w http.ResponseWriter, r *http.Request, user model.User) {
	access, refresh, err := h.issueTokens(r.Context(), user)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, model.AuthResponse{AccessToken: access, RefreshToken: refresh, User: user})
}

func (h *Handler) issueTokens(ctx context.Context, user model.User) (string, string, error) {
	access, err := h.tokens.AccessToken(user.ID, user.Email, user.Name)
	if err != nil {
		return "", "", err
	}
	refresh, err := h.tokens.RefreshToken()
	if err != nil {
		return "", "", err
	}
	if err := h.store.SaveRefreshToken(ctx, user.ID, refresh, h.tokens.RefreshExpiresAt()); err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func isBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
