package verification_test

import (
	"errors"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/verification"
	"mysso/backend/internal/store/memory"
)

func TestLookupDoesNotConsumeCodeWhenDownstreamCheckFails(t *testing.T) {
	st := memory.NewStore()
	now := time.Now().UTC()
	emailCode := domain.EmailVerificationCode{
		ID:        "evc-1",
		Email:     "alice@example.com",
		Purpose:   "delete_account",
		Code:      "123456",
		ExpiresAt: now.Add(5 * time.Minute),
		CreatedAt: now,
	}
	smsCode := domain.SMSVerificationCode{
		ID:        "svc-1",
		Phone:     "+8613800138000",
		Purpose:   "delete_account",
		Code:      "654321",
		ExpiresAt: now.Add(5 * time.Minute),
		CreatedAt: now,
	}
	if err := st.SaveEmailVerificationCode(emailCode); err != nil {
		t.Fatalf("SaveEmailVerificationCode: %v", err)
	}
	if err := st.SaveSMSVerificationCode(smsCode); err != nil {
		t.Fatalf("SaveSMSVerificationCode: %v", err)
	}

	// Simulate dual-OTP deletion flow where email code is valid, but SMS code is mistyped.
	recEmail, err := verification.LookupEmail(st, "alice@example.com", "delete_account", "123456", "invalid email code", nil)
	if err != nil {
		t.Fatalf("expected valid email lookup, got %v", err)
	}
	if _, err := verification.LookupSMS(st, "+8613800138000", "delete_account", "000000", "invalid sms code", nil); err == nil {
		t.Fatalf("expected invalid sms code error")
	}

	// Because ConsumeEmailVerificationCode was not called yet, the user's valid email code must still work on retry!
	recEmailRetry, err := verification.LookupEmail(st, "alice@example.com", "delete_account", "123456", "invalid email code", nil)
	if err != nil || recEmailRetry.ID != recEmail.ID {
		t.Fatalf("expected email code to remain unconsumed after downstream failure, got err=%v", err)
	}

	// Now both codes succeed and are consumed.
	if _, err := verification.VerifyAndConsumeEmail(st, "alice@example.com", "delete_account", "123456", "invalid email code", nil); err != nil {
		t.Fatalf("VerifyAndConsumeEmail: %v", err)
	}
	if _, err := verification.VerifyAndConsumeSMS(st, "+8613800138000", "delete_account", "654321", "invalid sms code", nil); err != nil {
		t.Fatalf("VerifyAndConsumeSMS: %v", err)
	}

	// Replay after consumption must fail.
	if _, err := verification.LookupEmail(st, "alice@example.com", "delete_account", "123456", "invalid email code", nil); err == nil {
		t.Fatalf("expected consumed email code to fail replay")
	}
}

func TestLookupIncrementsAttemptsAndPropagatesRateLimitError(t *testing.T) {
	st := memory.NewStore()
	now := time.Now().UTC()
	if err := st.SaveEmailVerificationCode(domain.EmailVerificationCode{
		ID:        "evc-2",
		Email:     "bob@example.com",
		Purpose:   "login",
		Code:      "888888",
		ExpiresAt: now.Add(5 * time.Minute),
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("SaveEmailVerificationCode: %v", err)
	}

	rateLimitSentinel := errors.New("too many failed attempts")
	_, err := verification.LookupEmail(st, "bob@example.com", "login", "111111", "invalid otp code", func() error {
		return rateLimitSentinel
	})
	if !errors.Is(err, rateLimitSentinel) {
		t.Fatalf("expected rate-limit error to take precedence, got %v", err)
	}

	// Exhaust remaining attempts (1 already recorded above + 4 more = 5 == DefaultMaxCodeAttempts).
	for i := 0; i < verification.DefaultMaxCodeAttempts-1; i++ {
		_, _ = verification.LookupEmail(st, "bob@example.com", "login", "111111", "invalid otp code", nil)
	}
	if _, err := verification.LookupEmail(st, "bob@example.com", "login", "888888", "invalid otp code", nil); err == nil {
		t.Fatalf("expected code to be invalidated after %d wrong attempts", verification.DefaultMaxCodeAttempts)
	}
}

func TestClearUserSecurityPolicyFlags(t *testing.T) {
	st := memory.NewStore()
	// Missing policy should be a no-op without creating a record.
	if err := authutil.ClearUserSecurityPolicyFlags(st, "u-missing", true, true, true, true); err != nil {
		t.Fatalf("unexpected error on missing policy: %v", err)
	}
	if _, err := st.GetUserSecurityPolicy("u-missing"); err == nil {
		t.Fatalf("expected no policy row created when none existed")
	}

	if err := st.UpsertUserSecurityPolicy(domain.UserSecurityPolicy{
		UserID:                       "u-1",
		ForcePasswordChangeNextLogin: true,
		ForceMFAEnrollmentNextLogin:  true,
		LoginStepUpMode:              domain.LoginStepUpModeEmail,
	}); err != nil {
		t.Fatalf("UpsertUserSecurityPolicy: %v", err)
	}
	if err := authutil.ClearUserSecurityPolicyFlags(st, "u-1", false, false, false, true); err != nil {
		t.Fatalf("ClearUserSecurityPolicyFlags: %v", err)
	}
	got, err := st.GetUserSecurityPolicy("u-1")
	if err != nil {
		t.Fatalf("GetUserSecurityPolicy: %v", err)
	}
	if got.ForcePasswordChangeNextLogin {
		t.Fatalf("expected ForcePasswordChangeNextLogin to be cleared")
	}
	if !got.ForceMFAEnrollmentNextLogin || got.LoginStepUpMode != domain.LoginStepUpModeEmail {
		t.Fatalf("expected other flags to remain untouched, got %+v", got)
	}
}
