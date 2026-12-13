// Package auth concentra JWT (HS256), refresh tokens e hash de senha (bcrypt).
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidToken é retornado quando o access token é inválido ou expirou.
var ErrInvalidToken = errors.New("token inválido")

// Tokens gera e valida access tokens e refresh tokens.
type Tokens struct {
	secret     []byte
	issuer     string
	audience   string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewTokens cria o serviço de tokens.
func NewTokens(secret, issuer, audience string, accessMinutes, refreshDays int) *Tokens {
	return &Tokens{
		secret:     []byte(secret),
		issuer:     issuer,
		audience:   audience,
		accessTTL:  time.Duration(accessMinutes) * time.Minute,
		refreshTTL: time.Duration(refreshDays) * 24 * time.Hour,
	}
}

// AccessToken gera um JWT com sub, email, name e jti.
func (t *Tokens) AccessToken(userID int64, email, name string) (string, error) {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"sub":   strconv.FormatInt(userID, 10),
		"email": email,
		"name":  name,
		"jti":   randomID(),
		"iss":   t.issuer,
		"aud":   t.audience,
		"iat":   now.Unix(),
		"exp":   now.Add(t.accessTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("assinar token: %w", err)
	}
	return signed, nil
}

// ParseAccess valida o JWT (assinatura, emissor, audiência e expiração) e devolve o ID do usuário.
func (t *Tokens) ParseAccess(raw string) (int64, error) {
	token, err := jwt.Parse(raw, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(t.issuer),
		jwt.WithAudience(t.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}
	sub, err := token.Claims.GetSubject()
	if err != nil {
		return 0, ErrInvalidToken
	}
	id, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return 0, ErrInvalidToken
	}
	return id, nil
}

// RefreshToken gera um refresh token aleatório de 64 bytes em base64.
func (t *Tokens) RefreshToken() (string, error) {
	buf := make([]byte, 64)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("gerar refresh token: %w", err)
	}
	return base64.StdEncoding.EncodeToString(buf), nil
}

// RefreshExpiresAt calcula a data de expiração do refresh token a partir de agora.
func (t *Tokens) RefreshExpiresAt() time.Time {
	return time.Now().UTC().Add(t.refreshTTL)
}

// HashPassword gera o hash bcrypt da senha.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash de senha: %w", err)
	}
	return string(h), nil
}

// CheckPassword compara a senha com o hash bcrypt.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

type ctxKey struct{}

// WithUserID guarda o ID do usuário autenticado no contexto.
func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// UserID lê o ID do usuário autenticado do contexto.
func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(ctxKey{}).(int64)
	return id, ok
}

func randomID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}
