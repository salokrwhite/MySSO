package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

const encryptedSecretPrefix = "enc:v1:"

// DeriveSymmetricKey derives a domain-separated 32-byte AES-256 key from the persistent OIDC RSA private key.
func (m *JWTManager) DeriveSymmetricKey(purpose string) ([]byte, error) {
	if m == nil || m.privateKey == nil {
		return nil, fmt.Errorf("jwt manager private key is unavailable")
	}
	der := x509.MarshalPKCS1PrivateKey(m.privateKey)
	h := sha256.New()
	_, _ = h.Write([]byte(strings.TrimSpace(purpose)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(der)
	return h.Sum(nil), nil
}

// DeriveKeyFromMaterial derives a domain-separated 32-byte AES-256 key from arbitrary secret material.
func DeriveKeyFromMaterial(purpose, material string) []byte {
	h := sha256.New()
	_, _ = h.Write([]byte(strings.TrimSpace(purpose)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(material))
	return h.Sum(nil)
}

// EncryptSecretWithKey encrypts a secret string with AES-256-GCM and prefixes it with "enc:v1:".
func EncryptSecretWithKey(key []byte, plaintext string) (string, error) {
	trimmed := strings.TrimSpace(plaintext)
	if trimmed == "" {
		return "", nil
	}
	if len(key) != 32 {
		return "", fmt.Errorf("invalid AES-256 key length: %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	sealed := gcm.Seal(nonce, nonce, []byte(trimmed), nil)
	return encryptedSecretPrefix + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// DecryptSecretWithKey decrypts an "enc:v1:" AES-256-GCM secret string.
// Unprefixed values are returned as-is to support deterministic unit-test fixtures.
func DecryptSecretWithKey(key []byte, stored string) (string, error) {
	trimmed := strings.TrimSpace(stored)
	if trimmed == "" {
		return "", nil
	}
	if !strings.HasPrefix(trimmed, encryptedSecretPrefix) {
		return trimmed, nil
	}
	if len(key) != 32 {
		return "", fmt.Errorf("invalid AES-256 key length: %d", len(key))
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(trimmed, encryptedSecretPrefix))
	if err != nil {
		return "", fmt.Errorf("decode encrypted secret: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	if len(raw) <= gcm.NonceSize() {
		return "", fmt.Errorf("encrypted secret payload too short")
	}
	nonce := raw[:gcm.NonceSize()]
	ciphertext := raw[gcm.NonceSize():]
	opened, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt secret: %w", err)
	}
	return string(opened), nil
}
