package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238 standard TOTP requires HMAC-SHA1 for universal authenticator app compatibility
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriodSeconds       = 30
	totpSecretByteLength    = 20
	DefaultRecoveryCodeSize = 8
	recoveryCodeAlphabet    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	magicLinkTokenBytes     = 32
)

var rawBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateTOTPSecret generates a 160-bit RFC 6238 Base32 secret without padding.
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, totpSecretByteLength)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return rawBase32.EncodeToString(buf), nil
}

// NormalizeTOTPSecret cleans user/storage Base32 TOTP secret formatting and returns both normalized Base32 and raw bytes.
func NormalizeTOTPSecret(secret string) (string, []byte, error) {
	cleaned := strings.ToUpper(strings.TrimSpace(secret))
	cleaned = strings.NewReplacer(" ", "", "-", "", "=", "").Replace(cleaned)
	if cleaned == "" {
		return "", nil, fmt.Errorf("empty totp secret")
	}
	decoded, err := rawBase32.DecodeString(cleaned)
	if err != nil || len(decoded) < 10 {
		return "", nil, fmt.Errorf("invalid totp secret")
	}
	return cleaned, decoded, nil
}

// BuildOTPAuthURI builds a standard otpauth://totp URI compatible with Google/Microsoft Authenticator and 1Password.
func BuildOTPAuthURI(issuer, accountName, secret string) string {
	cleanIssuer := strings.TrimSpace(issuer)
	if cleanIssuer == "" {
		cleanIssuer = "MySSO"
	}
	cleanIssuer = strings.ReplaceAll(cleanIssuer, ":", " ")
	cleanAccount := strings.TrimSpace(accountName)
	if cleanAccount == "" {
		cleanAccount = "user"
	}
	cleanSecret := strings.ToUpper(strings.TrimSpace(secret))

	label := url.PathEscape(cleanIssuer) + ":" + url.PathEscape(cleanAccount)
	q := url.Values{}
	q.Set("secret", cleanSecret)
	q.Set("issuer", cleanIssuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// GenerateTOTPCodeAt computes the 6-digit RFC 6238 TOTP code and time step for a given timestamp.
func GenerateTOTPCodeAt(secret string, at time.Time) (string, int64, error) {
	_, keyBytes, err := NormalizeTOTPSecret(secret)
	if err != nil {
		return "", 0, err
	}
	step := at.UTC().Unix() / totpPeriodSeconds
	if step < 0 {
		return "", 0, fmt.Errorf("invalid timestamp")
	}
	return hotp6Digits(keyBytes, uint64(step)), step, nil
}

// VerifyTOTPAt validates a 6-digit TOTP code across [-1, 0, +1] 30-second steps and enforces replay protection via lastStep.
func VerifyTOTPAt(secret, code string, now time.Time, lastStep int64) (int64, bool) {
	trimmedCode := strings.TrimSpace(code)
	if len(trimmedCode) != 6 {
		return 0, false
	}
	for i := 0; i < len(trimmedCode); i++ {
		if trimmedCode[i] < '0' || trimmedCode[i] > '9' {
			return 0, false
		}
	}
	_, keyBytes, err := NormalizeTOTPSecret(secret)
	if err != nil {
		return 0, false
	}
	baseStep := now.UTC().Unix() / totpPeriodSeconds
	if baseStep <= 0 {
		return 0, false
	}

	var matchedStep int64
	found := false
	for _, offset := range []int64{0, -1, 1} {
		candidateStep := baseStep + offset
		if candidateStep <= 0 || candidateStep <= lastStep {
			continue
		}
		expected := hotp6Digits(keyBytes, uint64(candidateStep))
		if subtle.ConstantTimeCompare([]byte(expected), []byte(trimmedCode)) == 1 && !found {
			matchedStep = candidateStep
			found = true
		}
	}
	return matchedStep, found
}

func hotp6Digits(key []byte, counter uint64) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binaryCode := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)
	otp := binaryCode % 1000000
	return fmt.Sprintf("%06d", otp)
}

// GenerateRecoveryCodes generates `count` single-use backup recovery codes formatted as XXXX-XXXX and their SHA-256 hashes.
func GenerateRecoveryCodes(count int) ([]string, []string, error) {
	if count <= 0 {
		count = DefaultRecoveryCodeSize
	}
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	seen := make(map[string]struct{}, count)

	var randomBytes [8]byte
	for len(plain) < count {
		if _, err := io.ReadFull(rand.Reader, randomBytes[:]); err != nil {
			return nil, nil, fmt.Errorf("generate recovery code entropy: %w", err)
		}
		var raw [8]byte
		for i := 0; i < 8; i++ {
			// 32-character alphabet => exact 5-bit mask with zero modulo bias.
			raw[i] = recoveryCodeAlphabet[randomBytes[i]&0x1f]
		}
		formatted := string(raw[:4]) + "-" + string(raw[4:])
		hash, ok := HashRecoveryCode(formatted)
		if !ok {
			continue
		}
		if _, exists := seen[hash]; exists {
			continue
		}
		seen[hash] = struct{}{}
		plain = append(plain, formatted)
		hashes = append(hashes, hash)
	}
	return plain, hashes, nil
}

// HashRecoveryCode normalizes a user-supplied recovery code (ignoring spaces, hyphens, and case) and returns its SHA-256 hex digest.
func HashRecoveryCode(code string) (string, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	normalized = strings.NewReplacer("-", "", " ", "").Replace(normalized)
	if len(normalized) != 8 {
		return "", false
	}
	for i := 0; i < len(normalized); i++ {
		if !strings.ContainsRune(recoveryCodeAlphabet, rune(normalized[i])) {
			return "", false
		}
	}
	sum := sha256.Sum256([]byte("mysso:recovery-code:v1:" + normalized))
	return hex.EncodeToString(sum[:]), true
}

// GenerateMagicLinkToken creates a 256-bit cryptographically random URL-safe token and its SHA-256 storage hash.
func GenerateMagicLinkToken() (string, string, error) {
	buf := make([]byte, magicLinkTokenBytes)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", "", fmt.Errorf("generate magic link token: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashMagicLinkToken(raw), nil
}

// HashMagicLinkToken computes the deterministic SHA-256 hex digest of a raw magic link token.
func HashMagicLinkToken(rawToken string) string {
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" || len(trimmed) > 512 {
		return ""
	}
	sum := sha256.Sum256([]byte("mysso:magic-link:v1:" + trimmed))
	return hex.EncodeToString(sum[:])
}
