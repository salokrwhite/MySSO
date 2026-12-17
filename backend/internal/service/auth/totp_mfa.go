package auth

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/totputil"
)

const (
	loginTOTPEnrollNamespace = "login_totp_enroll"
	loginTOTPEnrollTTL       = 10 * time.Minute
)

type TOTPSetupPayload = totputil.SetupPayload

func (s *AuthService) BeginLoginMFAEnrollmentTOTPSetup(challengeToken string) (TOTPSetupPayload, error) {
	if s.settings != nil && !s.settings.IsTOTPMFAEnabled() {
		return TOTPSetupPayload{}, fmt.Errorf("totp mfa is disabled")
	}
	challenge, user, err := s.loadLoginMFAEnrollmentChallenge(challengeToken)
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	return totputil.BeginSetup(s.deps, s.settings, user, loginTOTPEnrollNamespace, challenge.Token, loginTOTPEnrollTTL)
}

func (s *AuthService) verifyAndFinalizeLoginTOTPEnrollment(challengeToken, setupToken, otp string) (string, int64, []string, []string, error) {
	setupToken = strings.TrimSpace(setupToken)
	if setupToken == "" {
		return "", 0, nil, nil, fmt.Errorf("totp setup token is required")
	}
	ephemeralKey := strings.TrimSpace(challengeToken) + ":" + setupToken
	encryptedSecret, secret, err := totputil.LoadSetupSecret(s.deps, loginTOTPEnrollNamespace, ephemeralKey)
	if err != nil {
		return "", 0, nil, nil, err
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
	return encryptedSecret, matchedStep, plainCodes, codeHashes, nil
}

func (s *AuthService) verifyLoginTOTPOrRecoveryCode(user domain.User, otp string) error {
	var auditor authutil.AttemptAuditor
	if s.audit != nil {
		auditor = s.audit
	}
	return totputil.VerifyOrConsumeRecoveryCode(s.deps, auditor, user, otp, "invalid mfa code", "login_mfa")
}
