// Package database abre a conexão SQLite e aplica o schema.
package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // driver SQLite puro Go (sem CGO)
)

// schema replica as tabelas geradas pelas migrações EF Core do LittleStoreBackend.
// Datas são gravadas em texto ISO UTC de largura fixa (comparáveis) e preços em REAL.
const schema = `
CREATE TABLE IF NOT EXISTS Users (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT,
    Name      TEXT NOT NULL,
    Email     TEXT NOT NULL,
    Password  TEXT NOT NULL,
    CreatedAt TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS IX_Users_Email ON Users (Email);

CREATE TABLE IF NOT EXISTS Products (
    Id          INTEGER PRIMARY KEY AUTOINCREMENT,
    Name        TEXT NOT NULL,
    Description TEXT NOT NULL,
    Price       REAL NOT NULL,
    CreatedAt   TEXT NOT NULL,
    UpdatedAt   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS CartItems (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT,
    UserId    INTEGER NOT NULL REFERENCES Users (Id) ON DELETE CASCADE,
    ProductId INTEGER NOT NULL REFERENCES Products (Id) ON DELETE CASCADE,
    Quantity  INTEGER NOT NULL,
    CreatedAt TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS IX_CartItems_UserId_ProductId ON CartItems (UserId, ProductId);
CREATE INDEX IF NOT EXISTS IX_CartItems_ProductId ON CartItems (ProductId);

CREATE TABLE IF NOT EXISTS Favorites (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT,
    UserId    INTEGER NOT NULL REFERENCES Users (Id) ON DELETE CASCADE,
    ProductId INTEGER NOT NULL REFERENCES Products (Id) ON DELETE CASCADE,
    CreatedAt TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS IX_Favorites_UserId_ProductId ON Favorites (UserId, ProductId);
CREATE INDEX IF NOT EXISTS IX_Favorites_ProductId ON Favorites (ProductId);

CREATE TABLE IF NOT EXISTS Orders (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT,
    UserId    INTEGER NOT NULL REFERENCES Users (Id) ON DELETE CASCADE,
    Total     REAL NOT NULL,
    Status    TEXT NOT NULL,
    CreatedAt TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS IX_Orders_UserId ON Orders (UserId);

CREATE TABLE IF NOT EXISTS OrderItems (
    Id          INTEGER PRIMARY KEY AUTOINCREMENT,
    OrderId     INTEGER NOT NULL REFERENCES Orders (Id) ON DELETE CASCADE,
    ProductId   INTEGER NOT NULL,
    ProductName TEXT NOT NULL,
    Quantity    INTEGER NOT NULL,
    UnitPrice   REAL NOT NULL
);
CREATE INDEX IF NOT EXISTS IX_OrderItems_OrderId ON OrderItems (OrderId);

CREATE TABLE IF NOT EXISTS RefreshTokens (
    Id        INTEGER PRIMARY KEY AUTOINCREMENT,
    UserId    INTEGER NOT NULL REFERENCES Users (Id) ON DELETE CASCADE,
    Token     TEXT NOT NULL,
    ExpiresAt TEXT NOT NULL,
    RevokedAt TEXT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS IX_RefreshTokens_Token ON RefreshTokens (Token);
CREATE INDEX IF NOT EXISTS IX_RefreshTokens_UserId ON RefreshTokens (UserId);
`

// Open abre o banco SQLite com chaves estrangeiras habilitadas.
// MaxOpenConns=1 evita erros de "database is locked" com o driver SQLite.
func Open(path string) (*sql.DB, error) {
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectar sqlite: %w", err)
	}
	return db, nil
}

// Migrate cria as tabelas caso ainda não existam.
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("aplicar schema: %w", err)
	}
	return nil
}
