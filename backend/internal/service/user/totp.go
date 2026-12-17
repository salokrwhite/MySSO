package user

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
	totpSetupNamespace = "totp_setup"
	totpSetupTTL       = 10 * time.Minute
)

type TOTPSetupPayload = totputil.SetupPayload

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
	payload, err := totputil.BeginSetup(s.deps, s.settings, user, totpSetupNamespace, user.ID, totpSetupTTL)
	if err != nil {
		return TOTPSetupPayload{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.mfa.totp.setup_initiated", user.ID, nil)
	return payload, nil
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
	encryptedSecret, secret, err := totputil.LoadSetupSecret(s.deps, totpSetupNamespace, ephemeralKey)
	if err != nil {
		return domain.User{}, nil, err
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
	user.MFASecret = encryptedSecret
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
	var auditor authutil.AttemptAuditor
	if s.audit != nil {
		auditor = s.audit
	}
	return totputil.VerifyOrConsumeRecoveryCode(s.deps, auditor, user, code, "invalid current mfa code", "profile_reauth")
}
