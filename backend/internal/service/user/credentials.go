package user

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/service/common/verification"
	"mysso/backend/internal/store"
	"strings"
	"time"
)

func (s *UserService) UpdateUserMFAWithTOTP(userID string, enabled bool, method, currentPassword, currentMFACode, targetMFACode, totpSetupToken, ip, deviceID string, keepSessionToken ...string) (domain.User, []string, error) {
	keepToken := ""
	if len(keepSessionToken) > 0 {
		keepToken = strings.TrimSpace(keepSessionToken[0])
	}
	method = strings.ToLower(strings.TrimSpace(method))
	resolvedTargetCode := strings.TrimSpace(targetMFACode)
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, nil, err
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return domain.User{}, nil, err
	}
	wasMFAEnabled := authutil.EffectiveUserMFAEnabled(user)
	previousMFAMethod := authutil.EffectiveUserMFAMethod(user)
	if wasMFAEnabled {
		if err := s.VerifyCurrentMFA(user, currentMFACode, ip, deviceID); err != nil {
			return domain.User{}, nil, err
		}
		// Refresh user state in case VerifyCurrentMFA updated totp_last_step or consumed a recovery code.
		if refreshed, rErr := s.deps.Store.GetUser(userID); rErr == nil {
			user = refreshed
		}
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "update_mfa"); err != nil {
		return domain.User{}, nil, err
	}

	if !enabled {
		user.MFAEnabled = false
		user.MFAMethod = ""
		user.MFASecret = ""
		user.MFARecoveryCodeHashes = nil
		user.MFARecoveryCodesRemaining = 0
		user.TOTPLastStep = 0
		if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
			return domain.User{}, nil, err
		}
		s.audit.Record(user.ID, user.Role, "user.profile.update_mfa", user.ID, map[string]any{
			"enabled": false,
			"method":  "",
		})
		s.deps.AppendUserOperationLog(user.ID, "user.profile.update_mfa", user.ID, map[string]any{
			"enabled": false,
			"method":  "",
		})
		return user, nil, nil
	}

	if method != "email" && method != "sms" && method != "totp" {
		return domain.User{}, nil, fmt.Errorf("unsupported mfa method")
	}

	if method == "totp" {
		return s.completeUserTOTPEnablement(user, wasMFAEnabled, previousMFAMethod, currentMFACode, resolvedTargetCode, totpSetupToken, ip, deviceID, keepToken)
	}

	if method == "email" {
		if strings.TrimSpace(user.Email) == "" {
			return domain.User{}, nil, fmt.Errorf("email is not bound")
		}
		if !user.EmailVerified {
			return domain.User{}, nil, fmt.Errorf("email must be verified before enabling email mfa")
		}
	}
	if method == "sms" {
		if s.settings != nil && !s.settings.IsPhoneVerificationEnabled() {
			return domain.User{}, nil, fmt.Errorf("phone verification is disabled")
		}
		if strings.TrimSpace(user.Phone) == "" {
			return domain.User{}, nil, fmt.Errorf("phone is not bound")
		}
	}
	if !wasMFAEnabled {
		codeToCheck := resolvedTargetCode
		if codeToCheck == "" {
			codeToCheck = strings.TrimSpace(currentMFACode)
		}
		if err := s.VerifyTargetMFAChannel(user, method, codeToCheck, ip, deviceID); err != nil {
			return domain.User{}, nil, err
		}
	} else if method != previousMFAMethod {
		if err := s.VerifyTargetMFAChannel(user, method, resolvedTargetCode, ip, deviceID); err != nil {
			return domain.User{}, nil, err
		}
	}

	user.MFAEnabled = true
	user.MFAMethod = method
	user.MFASecret = ""
	user.MFARecoveryCodeHashes = nil
	user.MFARecoveryCodesRemaining = 0
	user.TOTPLastStep = 0
	if err := s.RevokeOtherSessionsForSecurityEvent(&user, keepToken); err != nil {
		return domain.User{}, nil, err
	}
	s.UpgradeSessionACRToMFA(keepToken)
	s.clearForceMFAEnrollmentIfSet(user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_mfa", user.ID, map[string]any{
		"enabled": true,
		"method":  method,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_mfa", user.ID, map[string]any{
		"enabled": true,
		"method":  method,
	})
	return user, nil, nil
}

// UpgradeSessionACRToMFA upgrades the kept browser session's ACR to "+mfa" right after the user
// has verified their password and new MFA factor (2FA or Passkey) in-session, so orgs requiring MFA
// immediately accept the current session without forcing a redundant logout/login cycle.
func (s *UserService) UpgradeSessionACRToMFA(sessionToken string) {
	token := strings.TrimSpace(sessionToken)
	if token == "" {
		return
	}
	sess, err := s.deps.Store.GetSession(token)
	if err != nil {
		return
	}
	if authutil.IsMultiFactorOrPasskeyACR(sess.ACR) {
		return
	}
	base := authutil.BaseLoginMethodFromACR(sess.ACR)
	if base == "" {
		base = "urn:mysso:acr:password"
	}
	if err := s.deps.Store.UpdateSessionACR(token, base+"+mfa"); err == nil {
		runtimekv.Default().PublishInvalidation("session_token", token)
	}
}

func (s *UserService) clearForceMFAEnrollmentIfSet(userID string) {
	_ = authutil.ClearUserSecurityPolicyFlags(s.deps.Store, userID, false, false, true, false)
}

func (s *UserService) SendCurrentMFACode(userID, currentPassword, ip, deviceID string, requestedMethod ...string) (int, string, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return 0, "", err
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return 0, "", err
	}
	targetMethod := ""
	if len(requestedMethod) > 0 {
		targetMethod = strings.TrimSpace(requestedMethod[0])
	}
	phoneEnabled := s.settings == nil || s.settings.IsPhoneVerificationEnabled()
	isExistingMFAReauth := targetMethod == ""
	if isExistingMFAReauth {
		if !authutil.EffectiveUserMFAEnabled(user) {
			return 0, "", fmt.Errorf("mfa is not enabled")
		}
		targetMethod = authutil.EffectiveUserMFAMethod(user)
		if targetMethod == "sms" && !phoneEnabled && strings.TrimSpace(user.Email) != "" {
			targetMethod = "email"
		}
	} else {
		if targetMethod != "email" && targetMethod != "sms" {
			return 0, "", fmt.Errorf("unsupported mfa method")
		}
		if targetMethod == "sms" && !phoneEnabled {
			return 0, "", fmt.Errorf("phone verification is disabled")
		}
	}
	switch targetMethod {
	case "email":
		if strings.TrimSpace(user.Email) == "" {
			return 0, "", fmt.Errorf("email is not bound")
		}
		if !isExistingMFAReauth && (!authutil.EffectiveUserMFAEnabled(user) || authutil.EffectiveUserMFAMethod(user) != "email") {
			if !user.EmailVerified {
				return 0, "", fmt.Errorf("email must be verified before enabling email mfa")
			}
		}
		cooldownSeconds, err := verification.SendEmailCode(s.deps, s.settings, user.Email, user.Country, "mfa_login", user.Email)
		return cooldownSeconds, "email", err
	case "sms":
		if !phoneEnabled {
			return 0, "", fmt.Errorf("phone verification is disabled")
		}
		if strings.TrimSpace(user.Phone) == "" {
			return 0, "", fmt.Errorf("phone is not bound")
		}
		cooldownSeconds, err := verification.SendSMSCode(s.deps, s.settings, user.Phone, "mfa_login", user.Email)
		return cooldownSeconds, "sms", err
	default:
		return 0, "", fmt.Errorf("current account uses a manual mfa code")
	}
}

func (s *UserService) UpdateUserEmail(userID, email, code, currentPassword, ip, deviceID string, currentMFACode ...string) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	code = strings.TrimSpace(code)
	if email == "" || code == "" {
		return domain.User{}, fmt.Errorf("email and verification code are required")
	}

	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	if user.AccountType == domain.AccountTypeManaged {
		return domain.User{}, fmt.Errorf("managed account email cannot be changed")
	}
	if strings.EqualFold(user.Email, email) {
		return domain.User{}, fmt.Errorf("new email must be different from current email")
	}
	if restrictedOrg, restricted := orgdomain.IsEmailDomainRestrictedForPlatformRegister(s.deps.Store, email); restricted {
		if m, mErr := s.deps.Store.GetOrgMember(restrictedOrg.ID, user.ID); mErr != nil || m.Status != domain.OrgMemberActive {
			return domain.User{}, fmt.Errorf("email domain is restricted by organization policy")
		}
	}
	if _, err := s.deps.Store.FindUserByEmail(email); err == nil {
		return domain.User{}, fmt.Errorf("user already exists")
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return domain.User{}, err
	}
	mfaCode := ""
	if len(currentMFACode) > 0 {
		mfaCode = currentMFACode[0]
	}
	if err := s.VerifyCurrentMFA(user, mfaCode, ip, deviceID); err != nil {
		return domain.User{}, err
	}
	if refreshed, rErr := s.deps.Store.GetUser(user.ID); rErr == nil {
		user = refreshed
	}

	attempt := userAttemptAuditContext{
		Kind:       "email_code_verify",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return domain.User{}, err
	}
	codeRecord, err := verification.LookupEmail(s.deps.Store, email, "change_email", code, "invalid or expired verification code", func() error {
		return s.failUserAttempt(attempt, "invalid_code")
	})
	if err != nil {
		return domain.User{}, err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "change_email"); err != nil {
		return domain.User{}, err
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(codeRecord.ID); err != nil {
		return domain.User{}, err
	}
	s.resetUserAttempt(attempt)

	previousEmail := user.Email
	user.Email = email
	user.EmailVerified = true
	if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
		return domain.User{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.profile.update_email", user.ID, map[string]any{
		"previous_email": previousEmail,
		"email":          email,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_email", user.ID, map[string]any{
		"previous_email": previousEmail,
		"email":          email,
	})
	return user, nil
}

func (s *UserService) UpdateUserPhoneWithSession(userID, phone, code, currentPhoneCode, currentPassword, ip, deviceID, currentMFACode, keepSessionToken string) (domain.User, error) {
	if !s.settings.IsPhoneVerificationEnabled() {
		return domain.User{}, fmt.Errorf("phone verification is disabled")
	}
	phone = strings.TrimSpace(phone)
	code = strings.TrimSpace(code)
	currentPhoneCode = strings.TrimSpace(currentPhoneCode)
	if phone == "" || code == "" {
		return domain.User{}, fmt.Errorf("phone and new phone verification code are required")
	}

	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	currentPhone := strings.TrimSpace(user.Phone)
	if strings.TrimSpace(user.Phone) == phone {
		return domain.User{}, fmt.Errorf("new phone must be different from current phone")
	}
	if _, err := s.deps.Store.FindUserByPhone(phone); err == nil {
		return domain.User{}, fmt.Errorf("phone already bound")
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return domain.User{}, err
	}
	if authutil.EffectiveUserMFAEnabled(user) && authutil.EffectiveUserMFAMethod(user) != "sms" {
		if err := s.VerifyCurrentMFA(user, currentMFACode, ip, deviceID); err != nil {
			return domain.User{}, err
		}
		if refreshed, rErr := s.deps.Store.GetUser(user.ID); rErr == nil {
			user = refreshed
		}
	}
	attempt := userAttemptAuditContext{
		Kind:       "sms_code_verify",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return domain.User{}, err
	}
	var currentVerificationID string
	if currentPhone != "" {
		if currentPhoneCode == "" {
			return domain.User{}, fmt.Errorf("current phone verification code is required")
		}
		currentVerification, err := verification.LookupSMS(s.deps.Store, currentPhone, "verify_current_phone", currentPhoneCode, "invalid or expired current phone verification code", func() error {
			return s.failUserAttempt(attempt, "invalid_current_phone_code")
		})
		if err != nil {
			return domain.User{}, err
		}
		currentVerificationID = currentVerification.ID
	}

	codeRecord, err := verification.LookupSMS(s.deps.Store, phone, "change_phone", code, "invalid or expired new phone verification code", func() error {
		return s.failUserAttempt(attempt, "invalid_code")
	})
	if err != nil {
		return domain.User{}, err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "change_phone"); err != nil {
		return domain.User{}, err
	}
	policy, policyErr := s.deps.Store.GetUserSecurityPolicy(user.ID)
	if policyErr != nil && policyErr != store.ErrNotFound {
		return domain.User{}, policyErr
	}
	if currentVerificationID != "" {
		if err := s.deps.Store.ConsumeSMSVerificationCode(currentVerificationID); err != nil {
			return domain.User{}, err
		}
	}
	if err := s.deps.Store.ConsumeSMSVerificationCode(codeRecord.ID); err != nil {
		return domain.User{}, err
	}
	s.resetUserAttempt(attempt)

	previousPhone := user.Phone
	user.Phone = phone
	if policy.ForcePhoneBindingNextLogin || user.Status == domain.UserPending {
		user.Status = domain.UserActive
		if policy.ForcePhoneBindingNextLogin {
			_ = authutil.ClearUserSecurityPolicyFlags(s.deps.Store, user.ID, true, false, false, false)
		}
	}
	if strings.TrimSpace(previousPhone) == "" {
		// First-time phone binding: revoke other device sessions while keeping the current browser logged in.
		if err := s.RevokeOtherSessionsForSecurityEvent(&user, keepSessionToken); err != nil {
			return domain.User{}, err
		}
	} else {
		// Changing an already-bound phone number: invalidate all sessions globally.
		if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
			return domain.User{}, err
		}
	}
	s.audit.Record(user.ID, user.Role, "user.profile.update_phone", user.ID, map[string]any{
		"previous_phone": previousPhone,
		"phone":          phone,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_phone", user.ID, map[string]any{
		"previous_phone": previousPhone,
		"phone":          phone,
	})
	return user, nil
}

func (s *UserService) SendPhoneVerificationCode(userID, phone, purpose string) (int, error) {
	phone = strings.TrimSpace(phone)
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !s.settings.IsPhoneVerificationEnabled() {
		return 0, fmt.Errorf("phone verification is disabled")
	}
	if phone == "" {
		return 0, fmt.Errorf("phone is required")
	}
	if purpose != "verify_current_phone" && purpose != "change_phone" && purpose != "delete_account" {
		return 0, fmt.Errorf("unsupported sms verification purpose")
	}

	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return 0, err
	}
	currentPhone := strings.TrimSpace(user.Phone)
	if purpose == "verify_current_phone" {
		if currentPhone == "" {
			return 0, fmt.Errorf("current phone is not bound")
		}
		if phone != currentPhone {
			return 0, fmt.Errorf("phone does not match current bound phone")
		}
	}
	if purpose == "change_phone" {
		if phone == currentPhone {
			return 0, fmt.Errorf("new phone must be different from current phone")
		}
		if _, err := s.deps.Store.FindUserByPhone(phone); err == nil {
			return 0, fmt.Errorf("phone already bound")
		}
	}
	if purpose == "delete_account" {
		if currentPhone == "" {
			return 0, fmt.Errorf("current phone is not bound")
		}
		if phone != currentPhone {
			return 0, fmt.Errorf("phone does not match current bound phone")
		}
	}
	return verification.SendSMSCode(s.deps, s.settings, phone, purpose, user.Email)
}

func (s *UserService) UpdateUserPassword(userID, currentPassword, newPassword, ip, deviceID string, currentMFACode ...string) error {
	currentPassword = strings.TrimSpace(currentPassword)
	newPassword = strings.TrimSpace(newPassword)
	if currentPassword == "" || newPassword == "" {
		return fmt.Errorf("current password and new password are required")
	}

	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return err
	}
	pwdPolicy := s.settings.GetPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(newPassword, user.Email, pwdPolicy); err != nil {
		return err
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return err
	}
	mfaCode := ""
	if len(currentMFACode) > 0 {
		mfaCode = currentMFACode[0]
	}
	if err := s.VerifyCurrentMFA(user, mfaCode, ip, deviceID); err != nil {
		return err
	}
	if refreshed, rErr := s.deps.Store.GetUser(user.ID); rErr == nil {
		user = refreshed
	}
	if err := passwordpolicy.CheckPasswordHistory(s.deps.Store, user.ID, newPassword, user.Password, pwdPolicy.HistoryCount); err != nil {
		return err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "change_password"); err != nil {
		return err
	}

	passwordHash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user.Password = passwordHash
	user.PasswordChangedAt = &now
	if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
		return err
	}
	passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, passwordHash, pwdPolicy.HistoryCount)
	s.clearForcePasswordChangePolicy(user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_password", user.ID, nil)
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_password", user.ID, nil)
	return nil
}

func (s *UserService) clearForcePasswordChangePolicy(userID string) {
	_ = authutil.ClearUserSecurityPolicyFlags(s.deps.Store, userID, false, false, false, true)
}

func (s *UserService) ResetUserPasswordByEmail(email, code, newPassword, ip, deviceID string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	code = strings.TrimSpace(code)
	newPassword = strings.TrimSpace(newPassword)
	if email == "" || code == "" || newPassword == "" {
		return fmt.Errorf("email, verification code and new password are required")
	}
	pwdPolicy := s.settings.GetPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(newPassword, email, pwdPolicy); err != nil {
		return err
	}

	attempt := userAttemptAuditContext{
		Kind:       "email_code_verify",
		Identifier: email,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return err
	}
	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		if limitErr := s.failUserAttempt(attempt, "user_not_found"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("invalid or expired verification code")
	}
	if user.AccountType == domain.AccountTypeManaged {
		return fmt.Errorf("managed account password must be reset by organization administrator")
	}
	if user.Role == domain.RoleAdmin {
		return fmt.Errorf("administrator password cannot be reset via public email verification")
	}
	if bindings, bErr := s.deps.Store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{user.ID}); bErr == nil && len(bindings) > 0 {
		return fmt.Errorf("administrator password cannot be reset via public email verification")
	}
	attempt.User = &user
	codeRecord, err := verification.LookupEmail(s.deps.Store, email, "reset_password", code, "invalid or expired verification code", func() error {
		return s.failUserAttempt(attempt, "invalid_code")
	})
	if err != nil {
		return err
	}
	if err := passwordpolicy.CheckPasswordHistory(s.deps.Store, user.ID, newPassword, user.Password, pwdPolicy.HistoryCount); err != nil {
		return err
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "reset_password"); err != nil {
		return err
	}
	passwordHash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(codeRecord.ID); err != nil {
		return err
	}

	now := time.Now().UTC()
	user.Password = passwordHash
	user.PasswordChangedAt = &now
	if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
		return err
	}
	passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, passwordHash, pwdPolicy.HistoryCount)
	s.clearForcePasswordChangePolicy(user.ID)
	s.resetUserAttempt(attempt)
	s.audit.Record(user.ID, user.Role, "user.password.reset_by_email", user.ID, map[string]any{
		"email": email,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.password.reset_by_email", user.ID, map[string]any{
		"email": email,
	})
	return nil
}

func (s *UserService) SendCurrentEmailVerificationCode(userID string) (int, error) {
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return 0, err
	}
	if user.EmailVerified {
		return 0, fmt.Errorf("email is already verified")
	}
	if strings.TrimSpace(user.Email) == "" {
		return 0, fmt.Errorf("email is not bound")
	}
	return verification.SendEmailCode(s.deps, s.settings, user.Email, user.Country, "verify_email", user.Email)
}

func (s *UserService) ConfirmCurrentEmailVerification(userID, code, ip, deviceID string) (domain.User, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return domain.User{}, fmt.Errorf("verification code is required")
	}
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	if user.EmailVerified {
		return user, nil
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if email == "" {
		return domain.User{}, fmt.Errorf("email is not bound")
	}
	attempt := userAttemptAuditContext{
		Kind:       "email_code_verify",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(attempt); err != nil {
		return domain.User{}, err
	}
	if _, err := verification.VerifyAndConsumeEmail(s.deps.Store, email, "verify_email", code, "invalid or expired verification code", func() error {
		return s.failUserAttempt(attempt, "invalid_code")
	}); err != nil {
		return domain.User{}, err
	}
	s.resetUserAttempt(attempt)
	user.EmailVerified = true
	user.EmailUnverified = false
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return domain.User{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.email.verify", user.ID, map[string]any{"email": user.Email})
	s.deps.AppendUserOperationLog(user.ID, "user.email.verify", user.ID, map[string]any{"email": user.Email})
	return user, nil
}
