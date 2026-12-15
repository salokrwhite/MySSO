package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	loginTOTPEnrollNamespace = "login_totp_enroll"
	loginTOTPEnrollTTL       = 10 * time.Minute
)

type TOTPSetupPayload struct {
	SetupToken  string `json:"setup_token"`
	Secret      string `json:"secret"`
	OTPAuthURL  string `json:"otpauth_url"`
	Issuer      string `json:"issuer"`
	AccountName string `json:"account_name"`
}

func (s *AuthService) resolveTOTPIssuer() string {
	if s.settings != nil {
		if sys, err := s.settings.GetSystemSettingsReadOnly(); err == nil && sys != nil && strings.TrimSpace(sys.SiteName) != "" {
			return strings.TrimSpace(sys.SiteName)
		}
	}
	return appdefaults.DefaultSiteName
}

func (s *AuthService) BeginLoginMFAEnrollmentTOTPSetup(challengeToken string) (TOTPSetupPayload, error) {
	if s.settings != nil && !s.settings.IsTOTPMFAEnabled() {
		return TOTPSetupPayload{}, fmt.Errorf("totp mfa is disabled")
	}
	challenge, user, err := s.loadLoginMFAEnrollmentChallenge(challengeToken)
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	secret, err := crypto.GenerateTOTPSecret()
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	encrypted, err := s.deps.EncryptTOTPSecret(secret)
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	setupToken := uuid.NewString()
	runtimekv.Default().SetEphemeral(loginTOTPEnrollNamespace, challenge.Token+":"+setupToken, []byte(encrypted), loginTOTPEnrollTTL)

	issuer := s.resolveTOTPIssuer()
	accountName := strings.TrimSpace(user.Email)
	if accountName == "" {
		accountName = strings.TrimSpace(user.DisplayName)
	}
	if accountName == "" {
		accountName = user.ID
	}
	return TOTPSetupPayload{
		SetupToken:  setupToken,
		Secret:      secret,
		OTPAuthURL:  crypto.BuildOTPAuthURI(issuer, accountName, secret),
		Issuer:      issuer,
		AccountName: accountName,
	}, nil
}

func (s *AuthService) verifyAndFinalizeLoginTOTPEnrollment(challengeToken, setupToken, otp string) (string, int64, []string, []string, error) {
	setupToken = strings.TrimSpace(setupToken)
	if setupToken == "" {
		return "", 0, nil, nil, fmt.Errorf("totp setup token is required")
	}
	ephemeralKey := strings.TrimSpace(challengeToken) + ":" + setupToken
	encryptedBytes, ok := runtimekv.Default().GetEphemeral(loginTOTPEnrollNamespace, ephemeralKey)
	if !ok || len(encryptedBytes) == 0 {
		return "", 0, nil, nil, fmt.Errorf("totp setup session expired, please generate a new QR code")
	}
	secret, err := s.deps.DecryptTOTPSecret(string(encryptedBytes))
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", 0, nil, nil, fmt.Errorf("invalid totp setup secret")
	}
	matchedStep, valid := crypto.VerifyTOTPAt(secret, strings.TrimSpace(otp), time.Now().UTC(), 0)
	if !valid {
		return "", 0, nil, nil, fmt.Errorf("invalid mfa enrollment verification code")
	}
	runtimekv.Default().DeleteEphemeral(loginTOTPEnrollNamespace, ephemeralKey)
	plainCodes, codeHashes, err := crypto.GenerateRecoveryCodes(crypto.DefaultRecoveryCodeSize)
	if err != nil {
		return "", 0, nil, nil, err
	}
	return string(encryptedBytes), matchedStep, plainCodes, codeHashes, nil
}

func (s *AuthService) verifyLoginTOTPOrRecoveryCode(user domain.User, otp string) error {
	trimmed := strings.TrimSpace(otp)
	if trimmed == "" {
		return fmt.Errorf("invalid mfa code")
	}
	if len(trimmed) == 6 {
		secret, err := s.deps.DecryptTOTPSecret(user.MFASecret)
		if err != nil || strings.TrimSpace(secret) == "" {
			return fmt.Errorf("invalid mfa code")
		}
		matchedStep, ok := crypto.VerifyTOTPAt(secret, trimmed, time.Now().UTC(), user.TOTPLastStep)
		if !ok {
			return fmt.Errorf("invalid mfa code")
		}
		claimed, err := s.deps.Store.ClaimUserTOTPStep(user.ID, matchedStep)
		if err != nil || !claimed {
			return fmt.Errorf("invalid mfa code")
		}
		return nil
	}
	codeHash, ok := crypto.HashRecoveryCode(trimmed)
	if !ok {
		return fmt.Errorf("invalid mfa code")
	}
	remaining, err := s.deps.Store.ConsumeUserMFARecoveryCode(user.ID, codeHash)
	if err != nil {
		return fmt.Errorf("invalid mfa code")
	}
	s.audit.Record(user.ID, user.Role, "user.mfa.recovery_code.used", user.ID, map[string]any{
		"context":   "login_mfa",
		"remaining": remaining,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.mfa.recovery_code.used", user.ID, map[string]any{
		"context":   "login_mfa",
		"remaining": remaining,
	})
	return nil
}
