package user

import (
	"fmt"
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/authutil"
	riskservice "mysso/backend/internal/service/risk"
)

func (s *UserService) VerifyCurrentPassword(user domain.User, currentPassword, ip, deviceID string) error {
	currentPassword = strings.TrimSpace(currentPassword)
	if currentPassword == "" {
		return fmt.Errorf("current password is required")
	}

	attempt := userAttemptAuditContext{
		Kind:       "password_reauth",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return err
	}
	if !security.VerifyPassword(currentPassword, user.Password) {
		if limitErr := s.failUserAttempt(attempt, "invalid_password"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("current password is incorrect")
	}
	s.resetUserAttempt(attempt)
	return nil
}

func (s *UserService) VerifyCurrentMFA(user domain.User, currentMFACode, ip, deviceID string) error {
	if !authutil.EffectiveUserMFAEnabled(user) {
		return nil
	}
	currentMFACode = strings.TrimSpace(currentMFACode)
	if currentMFACode == "" {
		return fmt.Errorf("current mfa code is required")
	}

	attempt := userAttemptAuditContext{
		Kind:       "mfa_reauth",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return err
	}

	var err error
	effectiveMethod := authutil.EffectiveUserMFAMethod(user)
	if effectiveMethod == "sms" && s.settings != nil && !s.settings.IsPhoneVerificationEnabled() && strings.TrimSpace(user.Email) != "" {
		effectiveMethod = "email"
	}
	switch effectiveMethod {
	case "email":
		target := strings.TrimSpace(user.Email)
		var verification domain.EmailVerificationCode
		verification, err = s.deps.Store.GetEmailVerificationCode(target, "mfa_login", currentMFACode)
		if err != nil {
			_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(target, "mfa_login", 5)
		} else {
			err = s.deps.Store.ConsumeEmailVerificationCode(verification.ID)
		}
	case "sms":
		target := strings.TrimSpace(user.Phone)
		var verification domain.SMSVerificationCode
		verification, err = s.deps.Store.GetSMSVerificationCode(target, "mfa_login", currentMFACode)
		if err != nil {
			_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(target, "mfa_login", 5)
		} else {
			err = s.deps.Store.ConsumeSMSVerificationCode(verification.ID)
		}
	case "totp":
		err = s.verifyUserTOTPOrRecoveryCode(user, currentMFACode)
	default:
		if strings.TrimSpace(user.MFASecret) == "" || strings.TrimSpace(user.MFASecret) != currentMFACode {
			err = fmt.Errorf("invalid current mfa code")
		}
	}
	if err != nil {
		if limitErr := s.failUserAttempt(attempt, "invalid_code"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("invalid current mfa code")
	}
	s.resetUserAttempt(attempt)
	return nil
}

func (s *UserService) VerifyTargetMFAChannel(user domain.User, method, code, ip, deviceID string) error {
	method = strings.TrimSpace(method)
	code = strings.TrimSpace(code)
	if method == "sms" && s.settings != nil && !s.settings.IsPhoneVerificationEnabled() {
		return fmt.Errorf("phone verification is disabled")
	}
	if code == "" {
		return fmt.Errorf("mfa verification code is required")
	}
	attempt := userAttemptAuditContext{
		Kind:       "mfa_reauth",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return err
	}
	var err error
	switch method {
	case "email":
		target := strings.TrimSpace(user.Email)
		verification, getErr := s.deps.Store.GetEmailVerificationCode(target, "mfa_login", code)
		if getErr != nil {
			_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(target, "mfa_login", 5)
			err = getErr
		} else {
			err = s.deps.Store.ConsumeEmailVerificationCode(verification.ID)
		}
	case "sms":
		target := strings.TrimSpace(user.Phone)
		verification, getErr := s.deps.Store.GetSMSVerificationCode(target, "mfa_login", code)
		if getErr != nil {
			_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(target, "mfa_login", 5)
			err = getErr
		} else {
			err = s.deps.Store.ConsumeSMSVerificationCode(verification.ID)
		}
	default:
		return fmt.Errorf("unsupported mfa method")
	}
	if err != nil {
		if limitErr := s.failUserAttempt(attempt, "invalid_target_mfa_code"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("invalid or expired mfa verification code")
	}
	s.resetUserAttempt(attempt)
	return nil
}

func (s *UserService) InvalidateAuthForSecurityEvent(user *domain.User) error {
	if user == nil {
		return fmt.Errorf("user is required")
	}
	user.AuthVersion++
	if err := s.deps.Store.UpdateUserAndInvalidateAuth(*user); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	return nil
}

// RevokeOtherSessionsForSecurityEvent persists user security updates and revokes
// sessions on other devices while preserving the caller's active browser session.
func (s *UserService) RevokeOtherSessionsForSecurityEvent(user *domain.User, keepSessionToken string) error {
	if user == nil {
		return fmt.Errorf("user is required")
	}
	if err := s.deps.Store.UpdateUser(*user); err != nil {
		return err
	}
	if keep := strings.TrimSpace(keepSessionToken); keep != "" {
		if err := s.deps.Store.DeleteOtherSessions(user.ID, keep); err != nil {
			return err
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	return nil
}

func (s *UserService) enforceSecurityOperationRisk(user domain.User, ip, deviceID, operation string) error {
	if s.risk == nil || user.Role == domain.RoleAdmin {
		return nil
	}
	assessment, err := s.risk.AssessSecurityOperation(user, ip, deviceID, operation)
	if err != nil {
		return err
	}
	if assessment.Action != riskservice.ActionAllow {
		s.risk.RecordLogin(user.ID, ip, "", riskservice.ClientInfo{ClientType: "web", Fingerprint: strings.TrimSpace(deviceID), Signals: []string{operation}}, assessment, false)
		return fmt.Errorf("access_denied")
	}
	return nil
}
