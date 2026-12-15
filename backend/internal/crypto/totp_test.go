package crypto

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestRFC6238VectorsAndReplayProtection(t *testing.T) {
	// RFC 6238 SHA1 test seed: "12345678901234567890"
	rfcSeed := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

	// T = 59s -> step 1 -> 8-digit 94287082 -> 6-digit 287082
	code59, step59, err := GenerateTOTPCodeAt(rfcSeed, time.Unix(59, 0).UTC())
	if err != nil {
		t.Fatalf("GenerateTOTPCodeAt(59): %v", err)
	}
	if step59 != 1 || code59 != "287082" {
		t.Fatalf("unexpected TOTP at 59s: code=%s step=%d, want 287082 step=1", code59, step59)
	}

	// T = 1111111109 -> step 37037036 -> 8-digit 07081804 -> 6-digit 081804
	at := time.Unix(1111111109, 0).UTC()
	code, step, err := GenerateTOTPCodeAt(rfcSeed, at)
	if err != nil {
		t.Fatalf("GenerateTOTPCodeAt(1111111109): %v", err)
	}
	if code != "081804" {
		t.Fatalf("unexpected TOTP at 1111111109: got %s, want 081804", code)
	}

	// Valid in current window
	matched, ok := VerifyTOTPAt(rfcSeed, code, at, 0)
	if !ok || matched != step {
		t.Fatalf("VerifyTOTPAt current step failed: ok=%v matched=%d want=%d", ok, matched, step)
	}

	// Valid with +1 step clock skew (+30s)
	matchedSkew, okSkew := VerifyTOTPAt(rfcSeed, code, at.Add(30*time.Second), 0)
	if !okSkew || matchedSkew != step {
		t.Fatalf("VerifyTOTPAt skew failed: ok=%v matched=%d want=%d", okSkew, matchedSkew, step)
	}

	// Replay at same or earlier step must be rejected
	if _, okReplay := VerifyTOTPAt(rfcSeed, code, at, matched); okReplay {
		t.Fatalf("expected replay at step %d to be rejected", matched)
	}

	// Outside +-1 window (+65s) must be rejected
	if _, okExpired := VerifyTOTPAt(rfcSeed, code, at.Add(65*time.Second), 0); okExpired {
		t.Fatalf("expected code outside +-1 step window to be rejected")
	}
}

func TestSecretGenerationOTPAuthAndRecoveryCodes(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	if len(secret) != 32 {
		t.Fatalf("expected 32-char base32 secret, got len=%d (%s)", len(secret), secret)
	}

	uri := BuildOTPAuthURI("小白账号", "alice@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth uri: %s", uri)
	}

	plain, hashes, err := GenerateRecoveryCodes(8)
	if err != nil {
		t.Fatalf("GenerateRecoveryCodes: %v", err)
	}
	if len(plain) != 8 || len(hashes) != 8 {
		t.Fatalf("expected 8 recovery codes, got %d / %d", len(plain), len(hashes))
	}
	normalizedInput := strings.ToLower(strings.ReplaceAll(plain[0], "-", " "))
	rehashed, ok := HashRecoveryCode(normalizedInput)
	if !ok || rehashed != hashes[0] {
		t.Fatalf("recovery code hash mismatch: ok=%v got=%s want=%s", ok, rehashed, hashes[0])
	}
}

func TestSecretboxEncryptDecryptAndTamper(t *testing.T) {
	key := DeriveKeyFromMaterial("mysso:totp-secret:v1", "unit-test-key-material")
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

	encrypted, err := EncryptSecretWithKey(key, secret)
	if err != nil {
		t.Fatalf("EncryptSecretWithKey: %v", err)
	}
	if !strings.HasPrefix(encrypted, "enc:v1:") || strings.Contains(encrypted, secret) {
		t.Fatalf("expected encrypted payload with enc:v1: prefix, got %s", encrypted)
	}

	decrypted, err := DecryptSecretWithKey(key, encrypted)
	if err != nil || decrypted != secret {
		t.Fatalf("DecryptSecretWithKey: err=%v got=%s want=%s", err, decrypted, secret)
	}

	wrongKey := DeriveKeyFromMaterial("mysso:totp-secret:v1", "other-key")
	if _, err := DecryptSecretWithKey(wrongKey, encrypted); err == nil {
		t.Fatalf("expected decryption with wrong key to fail")
	}
}
