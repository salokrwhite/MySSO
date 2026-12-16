package user

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
)

const (
	totpSetupNamespace = "totp_setup"
	totpSetupTTL       = 10 * time.Minute
)

type TOTPSetupPayload struct {
	SetupToken  string `json:"setup_token"`
	Secret      string `json:"secret"`
	OTPAuthURL  string `json:"otpauth_url"`
	Issuer      string `json:"issuer"`
	AccountName string `json:"account_name"`
}

func (s *UserService) resolveTOTPIssuer() string {
	if s.settings != nil {
		if sys, err := s.settings.GetSystemSettingsReadOnly(); err == nil && sys != nil && strings.TrimSpace(sys.SiteName) != "" {
			return strings.TrimSpace(sys.SiteName)
		}
	}
	return appdefaults.DefaultSiteName
}

func (s *UserService) BeginTOTPSetup(userID, currentPassword, ip, deviceID string) (TOTPSetupPayload, error) {
	if s.settings != nil && !s.settings.IsTOTPMFAEnabled() {
		return TOTPSetupPayload{}, fmt.Errorf("totp mfa is disabled")
	}
	user, err := s.deps.Store.GetUser(strings.TrimSpace(userID))
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return TOTPSetupPayload{}, err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "totp_setup"); err != nil {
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
	runtimekv.Default().SetEphemeral(totpSetupNamespace, user.ID+":"+setupToken, []byte(encrypted), totpSetupTTL)

	issuer := s.resolveTOTPIssuer()
	accountName := strings.TrimSpace(user.Email)
	if accountName == "" {
		accountName = strings.TrimSpace(user.DisplayName)
	}
	if accountName == "" {
		accountName = user.ID
	}
	s.audit.Record(user.ID, user.Role, "user.mfa.totp.setup_initiated", user.ID, nil)
	return TOTPSetupPayload{
		SetupToken:  setupToken,
		Secret:      secret,
		OTPAuthURL:  crypto.BuildOTPAuthURI(issuer, accountName, secret),
		Issuer:      issuer,
		AccountName: accountName,
	}, nil
}

func (s *UserService) completeUserTOTPEnablement(
	user domain.User,
	wasMFAEnabled bool,
	previousMFAMethod, currentMFACode, targetMFACode, totpSetupToken, ip, deviceID, keepSessionToken string,
) (domain.User, []string, error) {
	totpSetupToken = strings.TrimSpace(totpSetupToken)
	if totpSetupToken == "" {
		if wasMFAEnabled && previousMFAMethod == "totp" {
			return user, nil, nil
		}
		return domain.User{}, nil, fmt.Errorf("totp setup token is required")
	}
	if s.settings != nil && !s.settings.IsTOTPMFAEnabled() {
		return domain.User{}, nil, fmt.Errorf("totp mfa is disabled")
	}

	ephemeralKey := user.ID + ":" + totpSetupToken
	encryptedBytes, ok := runtimekv.Default().GetEphemeral(totpSetupNamespace, ephemeralKey)
	if !ok || len(encryptedBytes) == 0 {
		return domain.User{}, nil, fmt.Errorf("totp setup session expired, please generate a new QR code")
	}
	secret, err := s.deps.DecryptTOTPSecret(string(encryptedBytes))
	if err != nil || strings.TrimSpace(secret) == "" {
		return domain.User{}, nil, fmt.Errorf("invalid totp setup secret")
	}

	codeToCheck := strings.TrimSpace(targetMFACode)
	if codeToCheck == "" && !wasMFAEnabled {
		codeToCheck = strings.TrimSpace(currentMFACode)
	}
	if codeToCheck == "" {
		return domain.User{}, nil, fmt.Errorf("totp verification code is required")
	}

	attempt := userAttemptAuditContext{
		Kind:       "mfa_reauth",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return domain.User{}, nil, err
	}
	matchedStep, valid := crypto.VerifyTOTPAt(secret, codeToCheck, time.Now().UTC(), 0)
	if !valid {
		if limitErr := s.failUserAttempt(attempt, "invalid_target_totp_code"); limitErr != nil {
			return domain.User{}, nil, limitErr
		}
		return domain.User{}, nil, fmt.Errorf("invalid or expired totp verification code")
	}
	s.resetUserAttempt(attempt)
	runtimekv.Default().DeleteEphemeral(totpSetupNamespace, ephemeralKey)

	plainCodes, codeHashes, err := crypto.GenerateRecoveryCodes(crypto.DefaultRecoveryCodeSize)
	if err != nil {
		return domain.User{}, nil, err
	}

	user.MFAEnabled = true
	user.MFAMethod = "totp"
	user.MFASecret = string(encryptedBytes)
	user.MFARecoveryCodeHashes = codeHashes
	user.MFARecoveryCodesRemaining = len(codeHashes)
	user.TOTPLastStep = matchedStep

	if err := s.RevokeOtherSessionsForSecurityEvent(&user, keepSessionToken); err != nil {
		return domain.User{}, nil, err
	}
	s.UpgradeSessionACRToMFA(keepSessionToken)
	s.clearForceMFAEnrollmentIfSet(user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_mfa", user.ID, map[string]any{
		"enabled": true,
		"method":  "totp",
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_mfa", user.ID, map[string]any{
		"enabled": true,
		"method":  "totp",
	})
	return user, plainCodes, nil
}

func (s *UserService) RegenerateTOTPRecoveryCodes(userID, currentPassword, currentMFACode, ip, deviceID string) (domain.User, []string, error) {
	user, err := s.deps.Store.GetUser(strings.TrimSpace(userID))
	if err != nil {
		return domain.User{}, nil, err
	}
	if !authutil.EffectiveUserMFAEnabled(user) || authutil.EffectiveUserMFAMethod(user) != "totp" {
		return domain.User{}, nil, fmt.Errorf("totp mfa is not enabled")
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return domain.User{}, nil, err
	}
	if err := s.VerifyCurrentMFA(user, currentMFACode, ip, deviceID); err != nil {
		return domain.User{}, nil, err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "regenerate_recovery_codes"); err != nil {
		return domain.User{}, nil, err
	}
	if refreshed, rErr := s.deps.Store.GetUser(user.ID); rErr == nil {
		user = refreshed
	}
	plainCodes, codeHashes, err := crypto.GenerateRecoveryCodes(crypto.DefaultRecoveryCodeSize)
	if err != nil {
		return domain.User{}, nil, err
	}
	user.MFARecoveryCodeHashes = codeHashes
	user.MFARecoveryCodesRemaining = len(codeHashes)
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return domain.User{}, nil, err
	}
	s.audit.Record(user.ID, user.Role, "user.mfa.recovery_codes.regenerate", user.ID, map[string]any{
		"count": len(plainCodes),
	})
	s.deps.AppendUserOperationLog(user.ID, "user.mfa.recovery_codes.regenerate", user.ID, map[string]any{
		"count": len(plainCodes),
	})
	return user, plainCodes, nil
}

func (s *UserService) verifyUserTOTPOrRecoveryCode(user domain.User, code string) error {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return fmt.Errorf("invalid current mfa code")
	}
	if len(trimmed) == 6 {
		secret, err := s.deps.DecryptTOTPSecret(user.MFASecret)
		if err != nil || strings.TrimSpace(secret) == "" {
			return fmt.Errorf("invalid current mfa code")
		}
		matchedStep, ok := crypto.VerifyTOTPAt(secret, trimmed, time.Now().UTC(), user.TOTPLastStep)
		if !ok {
			return fmt.Errorf("invalid current mfa code")
		}
		claimed, err := s.deps.Store.ClaimUserTOTPStep(user.ID, matchedStep)
		if err != nil || !claimed {
			return fmt.Errorf("invalid current mfa code")
		}
		return nil
	}
	codeHash, ok := crypto.HashRecoveryCode(trimmed)
	if !ok {
		return fmt.Errorf("invalid current mfa code")
	}
	remaining, err := s.deps.Store.ConsumeUserMFARecoveryCode(user.ID, codeHash)
	if err != nil {
		return fmt.Errorf("invalid current mfa code")
	}
	s.audit.Record(user.ID, user.Role, "user.mfa.recovery_code.used", user.ID, map[string]any{
		"context":   "profile_reauth",
		"remaining": remaining,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.mfa.recovery_code.used", user.ID, map[string]any{
		"context":   "profile_reauth",
		"remaining": remaining,
	})
	return nil
}
