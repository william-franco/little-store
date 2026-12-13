package auth

import (
	"testing"
	"time"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	tokens := NewTokens("segredo", "little-store", "little-store", 60, 7)
	raw, err := tokens.AccessToken(42, "a@b.c", "Ana")
	if err != nil {
		t.Fatalf("gerar token: %v", err)
	}
	id, err := tokens.ParseAccess(raw)
	if err != nil || id != 42 {
		t.Fatalf("esperava id 42, veio %d (err %v)", id, err)
	}
}

func TestParseAccessRejeitaSegredoOuEmissorErrados(t *testing.T) {
	good := NewTokens("segredo", "little-store", "little-store", 60, 7)
	raw, _ := good.AccessToken(1, "a@b.c", "Ana")

	if _, err := NewTokens("outro", "little-store", "little-store", 60, 7).ParseAccess(raw); err == nil {
		t.Fatal("segredo diferente deveria falhar")
	}
	if _, err := NewTokens("segredo", "outro", "little-store", 60, 7).ParseAccess(raw); err == nil {
		t.Fatal("emissor diferente deveria falhar")
	}
}

func TestParseAccessRejeitaTokenExpirado(t *testing.T) {
	tokens := NewTokens("segredo", "little-store", "little-store", -1, 7)
	raw, _ := tokens.AccessToken(1, "a@b.c", "Ana")
	time.Sleep(10 * time.Millisecond)
	if _, err := tokens.ParseAccess(raw); err == nil {
		t.Fatal("token expirado deveria falhar")
	}
}

func TestPasswordHash(t *testing.T) {
	hash, err := HashPassword("Pass123!")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !CheckPassword(hash, "Pass123!") || CheckPassword(hash, "errada") {
		t.Fatal("verificação de senha incorreta")
	}
}
