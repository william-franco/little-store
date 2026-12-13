// Package config carrega as variáveis de ambiente da aplicação.
package config

import (
	"os"
	"strconv"
	"strings"
)

// Config agrupa as configurações lidas do ambiente.
type Config struct {
	Port               string
	AppEnv             string
	LogFormat          string
	CORSAllowedOrigins string
	DatabasePath       string
	JWTKey             string
	JWTIssuer          string
	JWTAudience        string
	JWTExpiresMinutes  int
	RefreshExpiresDays int
}

// Load lê as variáveis de ambiente e aplica os valores padrão (equivalentes ao appsettings do .NET).
func Load() Config {
	return Config{
		Port:               getEnv("PORT", "8080"),
		AppEnv:             getEnv("APP_ENV", ""),
		LogFormat:          getEnv("LOG_FORMAT", "text"),
		CORSAllowedOrigins: os.Getenv("CORS_ALLOWED_ORIGINS"),
		DatabasePath:       getEnv("DATABASE_PATH", "little_store.db"),
		JWTKey:             getEnv("JWT_KEY", "little-store-super-secret-key-2026-change-in-production"),
		JWTIssuer:          getEnv("JWT_ISSUER", "little-store"),
		JWTAudience:        getEnv("JWT_AUDIENCE", "little-store"),
		JWTExpiresMinutes:  getEnvInt("JWT_EXPIRES_MINUTES", 60),
		RefreshExpiresDays: getEnvInt("JWT_REFRESH_EXPIRES_DAYS", 7),
	}
}

// IsDevelopment indica se APP_ENV é development (libera Swagger e CORS aberto).
func (c Config) IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), "development")
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if n, err := strconv.Atoi(getEnv(key, "")); err == nil {
		return n
	}
	return fallback
}
