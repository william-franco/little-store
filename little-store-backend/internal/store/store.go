// Package store executa as consultas SQL do LittleStore.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/william-franco/little-store-backend/internal/model"
)

// ErrNotFound indica registro inexistente ou fora do escopo do usuário.
var ErrNotFound = errors.New("não encontrado")

// ErrConflict indica violação de unicidade (email, favorito).
var ErrConflict = errors.New("conflito")

// timeLayout é de largura fixa e UTC, para que a comparação textual no SQLite respeite a ordem cronológica.
const timeLayout = "2006-01-02T15:04:05.000Z"

// Store encapsula o acesso ao SQLite.
type Store struct {
	db *sql.DB
}

// New cria o store a partir de uma conexão aberta.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// RefreshRecord é um refresh token ativo com o usuário dono.
type RefreshRecord struct {
	ID     int64
	UserID int64
}

// ---------- Usuários e tokens ----------

// CreateUser insere um usuário. Retorna ErrConflict se o email já existir.
func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Users (Name, Email, Password, CreatedAt) VALUES (?, ?, ?, ?)`,
		name, email, passwordHash, fmtTime(now))
	if err != nil {
		if isUnique(err) {
			return model.User{}, ErrConflict
		}
		return model.User{}, fmt.Errorf("inserir usuário: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.User{ID: id, Name: name, Email: email, Password: passwordHash, CreatedAt: now}, nil
}

// UserByEmail busca o usuário pelo email (já normalizado).
func (s *Store) UserByEmail(ctx context.Context, email string) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Email = ?`, email)
}

// UserByID busca o usuário pelo ID.
func (s *Store) UserByID(ctx context.Context, id int64) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Id = ?`, id)
}

func (s *Store) queryUser(ctx context.Context, query string, arg any) (model.User, error) {
	var u model.User
	var created string
	err := s.db.QueryRowContext(ctx, query, arg).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("consultar usuário: %w", err)
	}
	u.CreatedAt = parseTime(created)
	return u, nil
}

// SaveRefreshToken persiste um refresh token.
func (s *Store) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO RefreshTokens (UserId, Token, ExpiresAt, RevokedAt) VALUES (?, ?, ?, NULL)`,
		userID, token, fmtTime(expiresAt))
	if err != nil {
		return fmt.Errorf("salvar refresh token: %w", err)
	}
	return nil
}

// ActiveRefreshToken retorna o refresh token se existir, não estiver revogado e não tiver expirado.
func (s *Store) ActiveRefreshToken(ctx context.Context, token string) (RefreshRecord, error) {
	var rec RefreshRecord
	var expires string
	err := s.db.QueryRowContext(ctx,
		`SELECT Id, UserId, ExpiresAt FROM RefreshTokens WHERE Token = ? AND RevokedAt IS NULL`,
		token).Scan(&rec.ID, &rec.UserID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return RefreshRecord{}, ErrNotFound
	}
	if err != nil {
		return RefreshRecord{}, fmt.Errorf("consultar refresh token: %w", err)
	}
	if !parseTime(expires).After(time.Now().UTC()) {
		return RefreshRecord{}, ErrNotFound
	}
	return rec, nil
}

// RevokeRefreshToken marca o refresh token como revogado (logout ou rotação).
func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE RefreshTokens SET RevokedAt = ? WHERE Token = ? AND RevokedAt IS NULL`,
		fmtTime(time.Now().UTC()), token)
	if err != nil {
		return fmt.Errorf("revogar refresh token: %w", err)
	}
	return nil
}

// ---------- Produtos ----------

// ListProducts lista produtos ordenados por nome, com busca opcional em nome e descrição.
func (s *Store) ListProducts(ctx context.Context, search string) ([]model.Product, error) {
	query := `SELECT Id, Name, Description, Price, CreatedAt, UpdatedAt FROM Products`
	var args []any
	if term := strings.ToLower(strings.TrimSpace(search)); term != "" {
		query += ` WHERE LOWER(Name) LIKE ? OR LOWER(Description) LIKE ?`
		like := "%" + term + "%"
		args = append(args, like, like)
	}
	query += ` ORDER BY Name`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// ProductByID busca um produto pelo ID.
func (s *Store) ProductByID(ctx context.Context, id int64) (model.Product, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT Id, Name, Description, Price, CreatedAt, UpdatedAt FROM Products WHERE Id = ?`, id)
	p, err := scanProduct(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	return p, err
}

// CreateProduct insere um produto.
func (s *Store) CreateProduct(ctx context.Context, name, description string, price float64) (model.Product, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Products (Name, Description, Price, CreatedAt, UpdatedAt) VALUES (?, ?, ?, ?, ?)`,
		name, description, price, fmtTime(now), fmtTime(now))
	if err != nil {
		return model.Product{}, fmt.Errorf("inserir produto: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.Product{ID: id, Name: name, Description: description, Price: price, CreatedAt: now, UpdatedAt: now}, nil
}

// UpdateProduct atualiza nome, descrição e preço. Retorna ErrNotFound se o ID não existir.
func (s *Store) UpdateProduct(ctx context.Context, id int64, name, description string, price float64) (model.Product, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`UPDATE Products SET Name = ?, Description = ?, Price = ?, UpdatedAt = ? WHERE Id = ?`,
		name, description, price, fmtTime(now), id)
	if err != nil {
		return model.Product{}, fmt.Errorf("atualizar produto: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.Product{}, ErrNotFound
	}
	return s.ProductByID(ctx, id)
}

// DeleteProduct remove o produto (carrinhos e favoritos são removidos em cascata).
func (s *Store) DeleteProduct(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM Products WHERE Id = ?`, id)
	if err != nil {
		return fmt.Errorf("remover produto: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SeedProducts insere o catálogo inicial somente quando a tabela está vazia.
func (s *Store) SeedProducts(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM Products`).Scan(&count); err != nil {
		return fmt.Errorf("contar produtos: %w", err)
	}
	if count > 0 {
		return nil
	}
	now := fmtTime(time.Now().UTC())
	seed := []struct {
		name, desc string
		price      float64
	}{
		{"Camiseta Básica", "Camiseta 100% algodão, cores variadas", 49.90},
		{"Calça Jeans", "Jeans slim fit, azul escuro", 129.90},
		{"Tênis Casual", "Tênis confortável para o dia a dia", 199.90},
		{"Mochila Urbana", "Mochila com compartimento para notebook", 159.90},
		{"Boné Esportivo", "Boné ajustável, tecido respirável", 39.90},
		{"Relógio Digital", "Relógio resistente à água", 89.90},
		{"Fone Bluetooth", "Fone sem fio com cancelamento de ruído", 249.90},
		{"Garrafa Térmica", "Mantém bebidas quentes ou frias por 12h", 59.90},
	}
	for _, p := range seed {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO Products (Name, Description, Price, CreatedAt, UpdatedAt) VALUES (?, ?, ?, ?, ?)`,
			p.name, p.desc, p.price, now, now); err != nil {
			return fmt.Errorf("semear produto: %w", err)
		}
	}
	return nil
}

// ---------- Carrinho ----------

// ListCart retorna os itens do carrinho do usuário ordenados por data de criação.
func (s *Store) ListCart(ctx context.Context, userID int64) ([]model.CartItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.Id, c.ProductId, p.Name, p.Description, p.Price, c.Quantity
		FROM CartItems c JOIN Products p ON p.Id = c.ProductId
		WHERE c.UserId = ? ORDER BY c.CreatedAt`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar carrinho: %w", err)
	}
	defer rows.Close()

	items := []model.CartItem{}
	for rows.Next() {
		var it model.CartItem
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.Description, &it.UnitPrice, &it.Quantity); err != nil {
			return nil, fmt.Errorf("ler item do carrinho: %w", err)
		}
		it.LineTotal = it.UnitPrice * float64(it.Quantity)
		items = append(items, it)
	}
	return items, rows.Err()
}

// AddCartItem soma a quantidade se o produto já estiver no carrinho, senão insere.
func (s *Store) AddCartItem(ctx context.Context, userID, productID int64, quantity int) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE CartItems SET Quantity = Quantity + ? WHERE UserId = ? AND ProductId = ?`,
		quantity, userID, productID)
	if err != nil {
		return fmt.Errorf("atualizar item do carrinho: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO CartItems (UserId, ProductId, Quantity, CreatedAt) VALUES (?, ?, ?, ?)`,
		userID, productID, quantity, fmtTime(time.Now().UTC()))
	if err != nil {
		return fmt.Errorf("inserir item do carrinho: %w", err)
	}
	return nil
}

// CartItemIDByProduct retorna o ID da linha do carrinho do usuário para o produto.
func (s *Store) CartItemIDByProduct(ctx context.Context, userID, productID int64) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx,
		`SELECT Id FROM CartItems WHERE UserId = ? AND ProductId = ?`, userID, productID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

// CartItemByID retorna um item do carrinho do usuário já com dados do produto.
func (s *Store) CartItemByID(ctx context.Context, userID, itemID int64) (model.CartItem, error) {
	var it model.CartItem
	err := s.db.QueryRowContext(ctx, `
		SELECT c.Id, c.ProductId, p.Name, p.Description, p.Price, c.Quantity
		FROM CartItems c JOIN Products p ON p.Id = c.ProductId
		WHERE c.Id = ? AND c.UserId = ?`, itemID, userID).
		Scan(&it.ID, &it.ProductID, &it.ProductName, &it.Description, &it.UnitPrice, &it.Quantity)
	if errors.Is(err, sql.ErrNoRows) {
		return model.CartItem{}, ErrNotFound
	}
	if err != nil {
		return model.CartItem{}, fmt.Errorf("consultar item do carrinho: %w", err)
	}
	it.LineTotal = it.UnitPrice * float64(it.Quantity)
	return it, nil
}

// UpdateCartItemQuantity define a quantidade de um item do usuário.
func (s *Store) UpdateCartItemQuantity(ctx context.Context, userID, itemID int64, quantity int) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE CartItems SET Quantity = ? WHERE Id = ? AND UserId = ?`, quantity, itemID, userID)
	if err != nil {
		return fmt.Errorf("atualizar quantidade: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCartItem remove um item do carrinho do usuário.
func (s *Store) DeleteCartItem(ctx context.Context, userID, itemID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM CartItems WHERE Id = ? AND UserId = ?`, itemID, userID)
	if err != nil {
		return fmt.Errorf("remover item do carrinho: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ClearCart esvazia o carrinho do usuário.
func (s *Store) ClearCart(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM CartItems WHERE UserId = ?`, userID)
	if err != nil {
		return fmt.Errorf("esvaziar carrinho: %w", err)
	}
	return nil
}

// ---------- Pedidos ----------

// Checkout converte o carrinho em pedido "Completed" e esvazia o carrinho, em transação.
// Retorna ErrNotFound quando o carrinho está vazio.
func (s *Store) Checkout(ctx context.Context, userID int64) (model.OrderDetail, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.OrderDetail{}, fmt.Errorf("iniciar transação: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT c.ProductId, p.Name, p.Price, c.Quantity
		FROM CartItems c JOIN Products p ON p.Id = c.ProductId
		WHERE c.UserId = ? ORDER BY c.CreatedAt`, userID)
	if err != nil {
		return model.OrderDetail{}, fmt.Errorf("ler carrinho: %w", err)
	}
	var items []model.OrderItem
	for rows.Next() {
		var it model.OrderItem
		if err := rows.Scan(&it.ProductID, &it.ProductName, &it.UnitPrice, &it.Quantity); err != nil {
			_ = rows.Close()
			return model.OrderDetail{}, fmt.Errorf("ler item: %w", err)
		}
		it.LineTotal = it.UnitPrice * float64(it.Quantity)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return model.OrderDetail{}, err
	}
	_ = rows.Close()
	if len(items) == 0 {
		return model.OrderDetail{}, ErrNotFound
	}

	var total float64
	for _, it := range items {
		total += it.LineTotal
	}
	now := time.Now().UTC()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO Orders (UserId, Total, Status, CreatedAt) VALUES (?, ?, 'Completed', ?)`,
		userID, total, fmtTime(now))
	if err != nil {
		return model.OrderDetail{}, fmt.Errorf("inserir pedido: %w", err)
	}
	orderID, _ := res.LastInsertId()

	for i := range items {
		r, err := tx.ExecContext(ctx,
			`INSERT INTO OrderItems (OrderId, ProductId, ProductName, Quantity, UnitPrice) VALUES (?, ?, ?, ?, ?)`,
			orderID, items[i].ProductID, items[i].ProductName, items[i].Quantity, items[i].UnitPrice)
		if err != nil {
			return model.OrderDetail{}, fmt.Errorf("inserir item do pedido: %w", err)
		}
		items[i].ID, _ = r.LastInsertId()
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM CartItems WHERE UserId = ?`, userID); err != nil {
		return model.OrderDetail{}, fmt.Errorf("esvaziar carrinho: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return model.OrderDetail{}, fmt.Errorf("confirmar pedido: %w", err)
	}
	return model.OrderDetail{ID: orderID, Total: total, Status: "Completed", CreatedAt: now, Items: items}, nil
}

// ListOrders lista os pedidos do usuário do mais recente para o mais antigo.
func (s *Store) ListOrders(ctx context.Context, userID int64) ([]model.OrderSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT Id, Total, Status, CreatedAt FROM Orders WHERE UserId = ? ORDER BY CreatedAt DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar pedidos: %w", err)
	}
	defer rows.Close()

	orders := []model.OrderSummary{}
	for rows.Next() {
		var o model.OrderSummary
		var created string
		if err := rows.Scan(&o.ID, &o.Total, &o.Status, &created); err != nil {
			return nil, fmt.Errorf("ler pedido: %w", err)
		}
		o.CreatedAt = parseTime(created)
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// OrderByID retorna um pedido do usuário com seus itens.
func (s *Store) OrderByID(ctx context.Context, userID, orderID int64) (model.OrderDetail, error) {
	var o model.OrderDetail
	var created string
	err := s.db.QueryRowContext(ctx,
		`SELECT Id, Total, Status, CreatedAt FROM Orders WHERE Id = ? AND UserId = ?`, orderID, userID).
		Scan(&o.ID, &o.Total, &o.Status, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.OrderDetail{}, ErrNotFound
	}
	if err != nil {
		return model.OrderDetail{}, fmt.Errorf("consultar pedido: %w", err)
	}
	o.CreatedAt = parseTime(created)

	rows, err := s.db.QueryContext(ctx,
		`SELECT Id, ProductId, ProductName, Quantity, UnitPrice FROM OrderItems WHERE OrderId = ? ORDER BY Id`, orderID)
	if err != nil {
		return model.OrderDetail{}, fmt.Errorf("listar itens do pedido: %w", err)
	}
	defer rows.Close()

	o.Items = []model.OrderItem{}
	for rows.Next() {
		var it model.OrderItem
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.Quantity, &it.UnitPrice); err != nil {
			return model.OrderDetail{}, fmt.Errorf("ler item do pedido: %w", err)
		}
		it.LineTotal = it.UnitPrice * float64(it.Quantity)
		o.Items = append(o.Items, it)
	}
	return o, rows.Err()
}

// ---------- Favoritos ----------

// ListFavorites lista os produtos favoritados pelo usuário.
func (s *Store) ListFavorites(ctx context.Context, userID int64) ([]model.Product, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.Id, p.Name, p.Description, p.Price, p.CreatedAt, p.UpdatedAt
		FROM Favorites f JOIN Products p ON p.Id = f.ProductId
		WHERE f.UserId = ? ORDER BY f.CreatedAt DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar favoritos: %w", err)
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// IsFavorite indica se o produto está nos favoritos do usuário.
func (s *Store) IsFavorite(ctx context.Context, userID, productID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM Favorites WHERE UserId = ? AND ProductId = ?`, userID, productID).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("consultar favorito: %w", err)
	}
	return n > 0, nil
}

// AddFavorite adiciona o produto aos favoritos. Retorna ErrConflict se já existir.
func (s *Store) AddFavorite(ctx context.Context, userID, productID int64) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO Favorites (UserId, ProductId, CreatedAt) VALUES (?, ?, ?)`,
		userID, productID, fmtTime(time.Now().UTC()))
	if err != nil {
		if isUnique(err) {
			return ErrConflict
		}
		return fmt.Errorf("inserir favorito: %w", err)
	}
	return nil
}

// RemoveFavorite remove o produto dos favoritos do usuário.
func (s *Store) RemoveFavorite(ctx context.Context, userID, productID int64) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM Favorites WHERE UserId = ? AND ProductId = ?`, userID, productID)
	if err != nil {
		return fmt.Errorf("remover favorito: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- Helpers ----------

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(s scanner) (model.Product, error) {
	var p model.Product
	var created, updated string
	if err := s.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &created, &updated); err != nil {
		return model.Product{}, err
	}
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	return p, nil
}

func fmtTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}

func parseTime(s string) time.Time {
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
