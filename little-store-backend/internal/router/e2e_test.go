package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/config"
	"github.com/william-franco/little-store-backend/internal/database"
	"github.com/william-franco/little-store-backend/internal/handler"
	"github.com/william-franco/little-store-backend/internal/router"
	"github.com/william-franco/little-store-backend/internal/store"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	s := store.New(db)
	if err := s.SeedProducts(ctx); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg := config.Config{AppEnv: "development", JWTIssuer: "little-store", JWTAudience: "little-store"}
	tokens := auth.NewTokens("test-secret", cfg.JWTIssuer, cfg.JWTAudience, 60, 7)
	h := router.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), handler.New(s, tokens), tokens)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, srv *httptest.Server, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func decode(t *testing.T, data []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("json inválido %s: %v", data, err)
	}
}

func TestFluxoCompletoLittleStore(t *testing.T) {
	srv := newServer(t)

	resp, body := do(t, srv, http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"name": "Ana", "email": "  ANA@Test.local ", "password": "Pass123!"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("register: %d %s", resp.StatusCode, body)
	}
	var auth struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		User         struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	decode(t, body, &auth)
	if auth.User.Email != "ana@test.local" || auth.AccessToken == "" {
		t.Fatalf("register retornou dados inesperados: %s", body)
	}

	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"name": "Ana", "email": "ana@test.local", "password": "x"}); resp.StatusCode != http.StatusConflict {
		t.Fatalf("email duplicado deveria ser 409, veio %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"email": "ana@test.local", "password": "errada"}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("senha errada deveria ser 401, veio %d", resp.StatusCode)
	}

	token := auth.AccessToken
	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/products", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("produtos sem token deveria ser 401, veio %d", resp.StatusCode)
	}

	resp, body = do(t, srv, http.MethodGet, "/api/v1/products?search=camiseta", token, nil)
	var products []struct {
		ID    int64   `json:"id"`
		Price float64 `json:"price"`
	}
	decode(t, body, &products)
	if resp.StatusCode != http.StatusOK || len(products) != 1 {
		t.Fatalf("busca esperava 1 produto, veio %d: %s", len(products), body)
	}
	productID := products[0].ID

	resp, body = do(t, srv, http.MethodPost, "/api/v1/cart/items", token,
		map[string]any{"productId": productID, "quantity": 2})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add carrinho: %d %s", resp.StatusCode, body)
	}
	var item struct {
		ID        int64   `json:"id"`
		LineTotal float64 `json:"lineTotal"`
	}
	decode(t, body, &item)
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/cart/items", token,
		map[string]any{"productId": productID, "quantity": 1}); resp.StatusCode != http.StatusCreated {
		t.Fatalf("segundo add deveria ser 201")
	}

	resp, body = do(t, srv, http.MethodGet, "/api/v1/cart", token, nil)
	var cart struct {
		Items []struct {
			Quantity int `json:"quantity"`
		} `json:"items"`
		Total float64 `json:"total"`
	}
	decode(t, body, &cart)
	if resp.StatusCode != http.StatusOK || len(cart.Items) != 1 || cart.Items[0].Quantity != 3 {
		t.Fatalf("carrinho deveria somar quantidade para 3: %s", body)
	}

	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/favorites", token,
		map[string]any{"productId": productID}); resp.StatusCode != http.StatusCreated {
		t.Fatalf("favoritar: %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/favorites", token,
		map[string]any{"productId": productID}); resp.StatusCode != http.StatusConflict {
		t.Fatalf("favorito duplicado deveria ser 409")
	}

	resp, body = do(t, srv, http.MethodPost, "/api/v1/orders/checkout", token, nil)
	var order struct {
		ID     int64   `json:"id"`
		Total  float64 `json:"total"`
		Status string  `json:"status"`
	}
	decode(t, body, &order)
	if resp.StatusCode != http.StatusOK || order.Status != "Completed" {
		t.Fatalf("checkout: %d %s", resp.StatusCode, body)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/orders/checkout", token, nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("checkout com carrinho vazio deveria ser 400")
	}
	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/orders/"+itoa(order.ID), token, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("detalhe do pedido: %d", resp.StatusCode)
	}

	var refreshed struct {
		RefreshToken string `json:"refreshToken"`
	}
	resp, body = do(t, srv, http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refreshToken": auth.RefreshToken})
	decode(t, body, &refreshed)
	if resp.StatusCode != http.StatusOK || refreshed.RefreshToken == auth.RefreshToken {
		t.Fatalf("refresh deveria rotacionar o token: %d %s", resp.StatusCode, body)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/auth/refresh", "",
		map[string]string{"refreshToken": auth.RefreshToken}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("refresh antigo revogado deveria ser 401")
	}

	if resp, _ := do(t, srv, http.MethodPut, "/api/v1/products/"+itoa(productID), token,
		map[string]any{"name": "Camiseta", "description": "x", "price": 10}); resp.StatusCode != http.StatusOK {
		t.Fatalf("atualizar produto: %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodDelete, "/api/v1/products/"+itoa(productID), token, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("remover produto: %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/products/"+itoa(productID), token, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("produto removido deveria ser 404")
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
