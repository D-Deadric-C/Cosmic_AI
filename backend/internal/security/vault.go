// Package security provides the encrypted key vault, JWT verification and RBAC.
package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Vault encrypts/decrypts user provider API keys using AES-256-GCM.
// The master key is supplied (base64, 32 bytes) and never persisted by the app.
type Vault struct {
	gcm cipher.AEAD
}

// NewVault builds a Vault from a base64-encoded 32-byte master key.
func NewVault(masterKeyB64 string) (*Vault, error) {
	key, err := base64.StdEncoding.DecodeString(masterKeyB64)
	if err != nil {
		return nil, errors.New("vault: master key must be base64")
	}
	if len(key) != 32 {
		return nil, errors.New("vault: master key must decode to 32 bytes (AES-256)")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Vault{gcm: gcm}, nil
}

// Encrypt returns (ciphertext, nonce). Each call uses a fresh random nonce.
func (v *Vault) Encrypt(plaintext []byte) (ciphertext, nonce []byte, err error) {
	nonce = make([]byte, v.gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}
	ciphertext = v.gcm.Seal(nil, nonce, plaintext, nil)
	return ciphertext, nonce, nil
}

// Decrypt reverses Encrypt.
func (v *Vault) Decrypt(ciphertext, nonce []byte) ([]byte, error) {
	if len(nonce) != v.gcm.NonceSize() {
		return nil, errors.New("vault: invalid nonce length")
	}
	return v.gcm.Open(nil, nonce, ciphertext, nil)
}

// Mask returns a safe-to-display suffix of a secret, e.g. "sk-...AB12".
func Mask(secret string) string {
	if len(secret) <= 6 {
		return "****"
	}
	prefix := secret[:3]
	suffix := secret[len(secret)-4:]
	return prefix + "..." + suffix
}
