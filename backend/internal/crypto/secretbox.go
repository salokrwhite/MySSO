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

func deriveDomainKey(purpose string, material []byte) []byte {
	h := sha256.New()
	_, _ = h.Write([]byte(strings.TrimSpace(purpose)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(material)
	return h.Sum(nil)
}

func newAES256GCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("invalid AES-256 key length: %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	return gcm, nil
}

// DeriveSymmetricKey derives a domain-separated 32-byte AES-256 key from the persistent OIDC RSA private key.
func (m *JWTManager) DeriveSymmetricKey(purpose string) ([]byte, error) {
	if m == nil || m.privateKey == nil {
		return nil, fmt.Errorf("jwt manager private key is unavailable")
	}
	return deriveDomainKey(purpose, x509.MarshalPKCS1PrivateKey(m.privateKey)), nil
}

// DeriveKeyFromMaterial derives a domain-separated 32-byte AES-256 key from arbitrary secret material.
func DeriveKeyFromMaterial(purpose, material string) []byte {
	return deriveDomainKey(purpose, []byte(material))
}

// EncryptSecretWithKey encrypts a secret string with AES-256-GCM and prefixes it with "enc:v1:".
func EncryptSecretWithKey(key []byte, plaintext string) (string, error) {
	trimmed := strings.TrimSpace(plaintext)
	if trimmed == "" {
		return "", nil
	}
	gcm, err := newAES256GCM(key)
	if err != nil {
		return "", err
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
	gcm, err := newAES256GCM(key)
	if err != nil {
		return "", err
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(trimmed, encryptedSecretPrefix))
	if err != nil {
		return "", fmt.Errorf("decode encrypted secret: %w", err)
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
