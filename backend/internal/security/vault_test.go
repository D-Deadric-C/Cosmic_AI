package security

import (
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func newTestVault(t *testing.T) *Vault {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	v, err := NewVault(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestVaultRoundTrip(t *testing.T) {
	v := newTestVault(t)
	secret := []byte("sk-proj-supersecret-key-12345")

	ct, nonce, err := v.Encrypt(secret)
	if err != nil {
		t.Fatal(err)
	}
	if string(ct) == string(secret) {
		t.Fatal("ciphertext must not equal plaintext")
	}

	got, err := v.Decrypt(ct, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(secret) {
		t.Fatalf("round trip mismatch: got %q", got)
	}
}

func TestVaultRejectsBadKey(t *testing.T) {
	if _, err := NewVault("not-base64-or-wrong-size"); err == nil {
		t.Fatal("expected error for invalid master key")
	}
}

func TestMask(t *testing.T) {
	if got := Mask("sk-proj-ABCDEF1234"); got != "sk-...1234" {
		t.Fatalf("unexpected mask: %s", got)
	}
	if got := Mask("short"); got != "****" {
		t.Fatalf("unexpected mask for short secret: %s", got)
	}
}
