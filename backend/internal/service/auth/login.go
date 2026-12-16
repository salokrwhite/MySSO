package auth

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/authutil"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"strings"
	"time"
)

const timingSafeDummyBcryptHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (s *AuthService) StartPasswordLoginWithRisk(email, password, ip, deviceID string, verifyMFACaptcha func() error, clientRisk riskservice.ClientInfo, riskOptions PasswordLoginRiskOptions, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	attempt := authAttemptAuditContext{
		Kind:       "password_login",
		Identifier: email,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		_ = security.VerifyPassword(password, timingSafeDummyBcryptHash)
		if limitErr := s.failAuthAttempt(attempt, "user_not_found"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid credentials")
	}
	attempt.User = &user
	if !security.VerifyPassword(password, user.Password) {
		if limitErr := s.failAuthAttempt(attempt, "invalid_password"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid credentials")
	}
	if user.AccountType == domain.AccountTypeManaged {
		return PasswordLoginResult{}, fmt.Errorf("managed account must sign in via organization login")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(time.Now().UTC()) {
		return PasswordLoginResult{}, fmt.Errorf("invalid credentials")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		if limitErr := s.failAuthAttempt(attempt, "user_status_"+string(user.Status)); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, loginBlockedByUserStatus(user, "invalid credentials")
	}
	s.resetAuthAttempt(attempt)
	if authutil.EffectiveUserMFAEnabled(user) {
		challenge, err := s.createMFALoginChallengeWithPrimary(user, "", "urn:mysso:acr:password", verifyMFACaptcha, clientRisk)
		if err != nil {
			return PasswordLoginResult{}, err
		}
		return PasswordLoginResult{
			RequiresMFA:    true,
			ChallengeToken: challenge.Token,
			MFAMethod:      challenge.Method,
			MaskedTarget:   maskMFATarget(challenge.Method, challenge.Target),
			User:           user,
		}, nil
	}
	return s.continuePostAuthenticationWithRiskOptions(user, ip, "password", "urn:mysso:acr:password", clientRisk, postAuthRiskOptions{RiskCaptchaSatisfied: riskOptions.CaptchaSatisfied, RiskCaptchaAllowed: true}, binding...)
}

func resolveCompletedMFAAuthContext(primaryACR string) (loginMethod string, finalACR string) {
	switch strings.TrimSpace(primaryACR) {
	case "urn:mysso:acr:email-otp":
		return "email_otp", "urn:mysso:acr:email-otp+mfa"
	case "urn:mysso:acr:sms-otp":
		return "sms_otp", "urn:mysso:acr:sms-otp+mfa"
	case "urn:mysso:acr:qr-login":
		return "qr_login", "urn:mysso:acr:qr-login+mfa"
	case "urn:mysso:acr:magic-link":
		return "magic_link", "urn:mysso:acr:magic-link+mfa"
	default:
		return "password", "urn:mysso:acr:password+mfa"
	}
}

func (s *AuthService) CompletePasswordLoginMFA(challengeToken, otp, ip, deviceID string, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	challenge, user, err := s.loadMFALoginChallenge(challengeToken)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	attempt := authAttemptAuditContext{
		Kind:       "mfa_login",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	switch challenge.Method {
	case "email":
		verification, err := s.deps.Store.GetEmailVerificationCode(challenge.Target, "mfa_login", strings.TrimSpace(otp))
		if err != nil {
			_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(challenge.Target, "mfa_login", 5)
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, fmt.Errorf("invalid mfa code")
		}
		if err := s.deps.Store.ConsumeEmailVerificationCode(verification.ID); err != nil {
			return PasswordLoginResult{}, err
		}
	case "sms":
		verification, err := s.deps.Store.GetSMSVerificationCode(challenge.Target, "mfa_login", strings.TrimSpace(otp))
		if err != nil {
			_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(challenge.Target, "mfa_login", 5)
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, fmt.Errorf("invalid mfa code")
		}
		if err := s.deps.Store.ConsumeSMSVerificationCode(verification.ID); err != nil {
			return PasswordLoginResult{}, err
		}
	case "totp":
		if err := s.verifyLoginTOTPOrRecoveryCode(user, otp); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, fmt.Errorf("invalid mfa code")
		}
		if refreshed, rErr := s.deps.Store.GetUser(user.ID); rErr == nil {
			user = refreshed
		}
	default:
		return PasswordLoginResult{}, fmt.Errorf("unsupported mfa method")
	}
	if err := s.deps.Store.ConsumeMFALoginChallenge(challenge.Token, time.Now().UTC()); err != nil {
		return PasswordLoginResult{}, err
	}
	_ = s.deps.Store.DeleteMFALoginChallenge(challenge.Token)
	s.resetAuthAttempt(attempt)
	loginMethod, finalACR := resolveCompletedMFAAuthContext(challenge.PrimaryACR)
	return s.continuePostAuthenticationWithRiskOptions(user, ip, loginMethod, finalACR, decodeRiskClient(challenge.RiskClientJSON), postAuthRiskOptions{TargetOrgID: challenge.TargetOrgID}, binding...)
}

func (s *AuthService) LoginWithOTPWithRisk(email, otp, ip, deviceID string, clientRisk riskservice.ClientInfo, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	attempt := authAttemptAuditContext{
		Kind:       "email_otp_login",
		Identifier: email,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "user_not_found"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	attempt.User = &user
	verification, err := s.deps.Store.GetEmailVerificationCode(email, "login", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(email, "login", 5)
		if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	if user.AccountType == domain.AccountTypeManaged {
		return PasswordLoginResult{}, fmt.Errorf("managed account must sign in via organization login")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(time.Now().UTC()) {
		return PasswordLoginResult{}, fmt.Errorf("invalid credentials")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(time.Now().UTC()) {
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(verification.ID); err != nil {
		return PasswordLoginResult{}, err
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		if limitErr := s.failAuthAttempt(attempt, "user_status_"+string(user.Status)); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, loginBlockedByUserStatus(user, "invalid otp code")
	}
	s.resetAuthAttempt(attempt)
	if authutil.EffectiveUserMFAEnabled(user) {
		challenge, err := s.createMFALoginChallengeWithPrimary(user, "", "urn:mysso:acr:email-otp", nil, clientRisk)
		if err != nil {
			return PasswordLoginResult{}, err
		}
		return PasswordLoginResult{
			RequiresMFA:    true,
			ChallengeToken: challenge.Token,
			MFAMethod:      challenge.Method,
			MaskedTarget:   maskMFATarget(challenge.Method, challenge.Target),
			User:           user,
		}, nil
	}
	return s.continuePostAuthenticationWithRisk(user, ip, "email_otp", "urn:mysso:acr:email-otp", clientRisk, binding...)
}

func (s *AuthService) LoginWithPhoneOTPWithRisk(phone, otp, ip, deviceID string, clientRisk riskservice.ClientInfo, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	if !s.settings.IsPhoneVerificationEnabled() {
		return PasswordLoginResult{}, fmt.Errorf("phone verification is disabled")
	}
	phone = strings.TrimSpace(phone)
	attempt := authAttemptAuditContext{
		Kind:       "sms_otp_login",
		Identifier: phone,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	user, err := s.deps.Store.FindUserByPhone(phone)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "user_not_found"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	attempt.User = &user
	if user.AccountType == domain.AccountTypeManaged {
		if limitErr := s.failAuthAttempt(attempt, "managed_account"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	verification, err := s.deps.Store.GetSMSVerificationCode(phone, "login", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(phone, "login", 5)
		if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(time.Now().UTC()) {
		return PasswordLoginResult{}, fmt.Errorf("invalid otp code")
	}
	if err := s.deps.Store.ConsumeSMSVerificationCode(verification.ID); err != nil {
		return PasswordLoginResult{}, err
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		if limitErr := s.failAuthAttempt(attempt, "user_status_"+string(user.Status)); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, loginBlockedByUserStatus(user, "invalid otp code")
	}
	s.resetAuthAttempt(attempt)
	if authutil.EffectiveUserMFAEnabled(user) {
		challenge, err := s.createMFALoginChallengeWithPrimary(user, "", "urn:mysso:acr:sms-otp", nil, clientRisk)
		if err != nil {
			return PasswordLoginResult{}, err
		}
		return PasswordLoginResult{
			RequiresMFA:    true,
			ChallengeToken: challenge.Token,
			MFAMethod:      challenge.Method,
			MaskedTarget:   maskMFATarget(challenge.Method, challenge.Target),
			User:           user,
		}, nil
	}
	return s.continuePostAuthenticationWithRisk(user, ip, "sms_otp", "urn:mysso:acr:sms-otp", clientRisk, binding...)
}

func (s *AuthService) ConfirmDeletionLogin(challengeToken, ip string, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	challenge, err := s.deps.Store.GetDeletionLoginChallenge(strings.TrimSpace(challengeToken))
	if err != nil {
		return PasswordLoginResult{}, fmt.Errorf("deletion login challenge expired or invalid")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return PasswordLoginResult{}, fmt.Errorf("user not found")
	}
	if user.Status != domain.UserActive {
		return PasswordLoginResult{}, loginBlockedByUserStatus(user, fmt.Sprintf("user status is %s", user.Status))
	}
	now := time.Now().UTC()
	if err := s.enforceLoginAccessPolicy(user, challenge.TargetOrgID, ip, now); err != nil {
		return PasswordLoginResult{}, err
	}
	if err := s.deps.Store.ConsumeDeletionLoginChallenge(challenge.Token, now); err != nil {
		return PasswordLoginResult{}, err
	}
	_ = s.deps.Store.DeleteDeletionLoginChallenge(challenge.Token)
	if user.DeletionScheduledAt != nil {
		user, err = cancelUserDeletion(s.deps, s.audit, user, "deletion_login_confirm")
		if err != nil {
			return PasswordLoginResult{}, err
		}
	}
	clientRisk := decodeRiskClient(challenge.RiskClientJSON)
	sessionPolicy := s.settings.GetSessionPolicy()
	session, updatedUser, err := createLoginSessionWithMeta(s.deps, s.audit, user, ip, challenge.ACR, clientRisk.UserAgent, clientRisk.ClientType, sessionPolicy.AbsoluteTTL, binding...)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	if sessionPolicy.MaxConcurrentPerUser > 0 {
		enforceMaxConcurrentSessions(s, updatedUser.ID, session.Token, sessionPolicy.MaxConcurrentPerUser, time.Now().UTC())
	}
	session = s.applySessionTargetOrg(session, updatedUser, challenge.TargetOrgID)
	return PasswordLoginResult{Session: session, User: updatedUser}, nil
}

func (s *AuthService) createDeletionLoginChallengeWithRisk(user domain.User, acr, targetOrgID string, clientRisk riskservice.ClientInfo) (domain.DeletionLoginChallenge, error) {
	if user.DeletionScheduledAt == nil {
		return domain.DeletionLoginChallenge{}, fmt.Errorf("no deletion is pending")
	}
	challenge := domain.DeletionLoginChallenge{
		Token:               uuid.NewString(),
		UserID:              user.ID,
		ACR:                 strings.TrimSpace(acr),
		RiskClientJSON:      encodeRiskClient(clientRisk),
		TargetOrgID:         strings.TrimSpace(targetOrgID),
		DeletionScheduledAt: *user.DeletionScheduledAt,
		ExpiresAt:           time.Now().UTC().Add(10 * time.Minute),
		CreatedAt:           time.Now().UTC(),
	}
	if err := s.deps.Store.SaveDeletionLoginChallenge(challenge); err != nil {
		return domain.DeletionLoginChallenge{}, err
	}
	return challenge, nil
}

func (s *AuthService) ResendPasswordLoginMFAChallenge(challengeToken, ip, deviceID string) (int, string, string, error) {
	challenge, user, err := s.loadMFALoginChallenge(challengeToken)
	if err != nil {
		return 0, "", "", err
	}
	if challenge.Method == "totp" {
		return 0, "totp", "", fmt.Errorf("authenticator app codes do not need to be resent")
	}
	attempt := authAttemptAuditContext{
		Kind:       "mfa_resend",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	cooldownSeconds, err := s.sendMFALoginCode(challenge.Method, challenge.Target)
	if err != nil {
		return cooldownSeconds, "", "", err
	}
	s.auditAuthAttempt(attempt, "sent", "resent")
	return cooldownSeconds, challenge.Method, maskMFATarget(challenge.Method, challenge.Target), nil
}

func (s *AuthService) SendPasswordLoginMFAChallenge(email, password, ip, deviceID string) (int, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	if email == "" || password == "" {
		return 0, "", fmt.Errorf("email and password are required")
	}
	attempt := authAttemptAuditContext{
		Kind:       "password_login",
		Identifier: email,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return 0, "", err
	}
	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		_ = security.VerifyPassword(password, timingSafeDummyBcryptHash)
		if limitErr := s.failAuthAttempt(attempt, "user_not_found"); limitErr != nil {
			return 0, "", limitErr
		}
		return 0, "", fmt.Errorf("invalid credentials")
	}
	attempt.User = &user
	if !security.VerifyPassword(password, user.Password) {
		if limitErr := s.failAuthAttempt(attempt, "invalid_password"); limitErr != nil {
			return 0, "", limitErr
		}
		return 0, "", fmt.Errorf("invalid credentials")
	}
	if user.AccountType == domain.AccountTypeManaged {
		return 0, "", fmt.Errorf("managed account must sign in via organization login")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		if limitErr := s.failAuthAttempt(attempt, "user_status_"+string(user.Status)); limitErr != nil {
			return 0, "", limitErr
		}
		return 0, "", loginBlockedByUserStatus(user, "invalid credentials")
	}
	s.resetAuthAttempt(attempt)
	if !authutil.EffectiveUserMFAEnabled(user) {
		return 0, "", fmt.Errorf("mfa is not enabled")
	}

	phoneEnabled := s.settings == nil || s.settings.IsPhoneVerificationEnabled()
	effectiveMethod := authutil.EffectiveUserMFAMethod(user)
	if effectiveMethod == "sms" && !phoneEnabled && strings.TrimSpace(user.Email) != "" {
		effectiveMethod = "email"
	}
	switch effectiveMethod {
	case "email":
		cooldownSeconds, err := s.SendEmailVerificationCode(user.Email, user.Country, "mfa_login")
		return cooldownSeconds, "email", err
	case "sms":
		if !phoneEnabled {
			return 0, "", fmt.Errorf("phone verification is disabled")
		}
		cooldownSeconds, err := s.SendSMSVerificationCode(user.Phone, "mfa_login")
		return cooldownSeconds, "sms", err
	default:
		return 0, "", fmt.Errorf("current account uses a manual mfa code")
	}
}

func (s *AuthService) createMFALoginChallengeWithPrimary(user domain.User, targetOrgID, primaryACR string, verifyMFACaptcha func() error, clientRisk riskservice.ClientInfo) (domain.MFALoginChallenge, error) {
	phoneEnabled := s.settings == nil || s.settings.IsPhoneVerificationEnabled()
	method, target, err := resolveMFAMethodAndTarget(user, phoneEnabled)
	if err != nil {
		return domain.MFALoginChallenge{}, err
	}
	if method != "totp" {
		if verifyMFACaptcha != nil {
			if err := verifyMFACaptcha(); err != nil {
				return domain.MFALoginChallenge{}, err
			}
		}
		if _, err := s.sendMFALoginCode(method, target); err != nil {
			return domain.MFALoginChallenge{}, err
		}
	}
	if strings.TrimSpace(primaryACR) == "" {
		primaryACR = "urn:mysso:acr:password"
	}
	challenge := domain.MFALoginChallenge{
		Token:          uuid.NewString(),
		UserID:         user.ID,
		Method:         method,
		Target:         target,
		PrimaryACR:     strings.TrimSpace(primaryACR),
		RiskClientJSON: encodeRiskClient(clientRisk),
		TargetOrgID:    strings.TrimSpace(targetOrgID),
		ExpiresAt:      time.Now().UTC().Add(10 * time.Minute),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.deps.Store.SaveMFALoginChallenge(challenge); err != nil {
		return domain.MFALoginChallenge{}, err
	}
	return challenge, nil
}

func (s *AuthService) loadMFALoginChallenge(challengeToken string) (domain.MFALoginChallenge, domain.User, error) {
	challengeToken = strings.TrimSpace(challengeToken)
	if challengeToken == "" {
		return domain.MFALoginChallenge{}, domain.User{}, fmt.Errorf("mfa challenge token is required")
	}
	challenge, err := s.deps.Store.GetMFALoginChallenge(challengeToken)
	if err != nil {
		return domain.MFALoginChallenge{}, domain.User{}, fmt.Errorf("mfa challenge expired or invalid")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return domain.MFALoginChallenge{}, domain.User{}, fmt.Errorf("user not found")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return domain.MFALoginChallenge{}, domain.User{}, loginBlockedByUserStatus(user, fmt.Sprintf("user status is %s", user.Status))
	}
	return challenge, user, nil
}

func loginBlockedByUserStatus(user domain.User, fallback string) error {
	if user.Status != domain.UserFrozen {
		return fmt.Errorf("%s", fallback)
	}
	if reason := strings.TrimSpace(user.FreezeReason); reason != "" {
		return fmt.Errorf("该账户已冻结，理由 %s", reason)
	}
	return fmt.Errorf("该账户已冻结")
}

func (s *AuthService) sendMFALoginCode(method, target string) (int, error) {
	switch method {
	case "email":
		return s.SendEmailVerificationCode(target, "", "mfa_login")
	case "sms":
		return s.SendSMSVerificationCode(target, "mfa_login")
	default:
		return 0, fmt.Errorf("unsupported mfa method")
	}
}

func resolveMFAMethodAndTarget(user domain.User, phoneVerificationEnabled bool) (string, string, error) {
	switch authutil.EffectiveUserMFAMethod(user) {
	case "email":
		if strings.TrimSpace(user.Email) == "" {
			return "", "", fmt.Errorf("email is not bound")
		}
		return "email", strings.TrimSpace(user.Email), nil
	case "sms":
		if !phoneVerificationEnabled {
			if strings.TrimSpace(user.Email) != "" {
				return "email", strings.TrimSpace(user.Email), nil
			}
			return "", "", fmt.Errorf("phone verification is disabled")
		}
		if strings.TrimSpace(user.Phone) == "" {
			return "", "", fmt.Errorf("phone is not bound")
		}
		return "sms", strings.TrimSpace(user.Phone), nil
	case "totp":
		if strings.TrimSpace(user.MFASecret) == "" {
			return "", "", fmt.Errorf("totp is not configured")
		}
		return "totp", "authenticator", nil
	default:
		if strings.TrimSpace(user.Email) != "" {
			return "email", strings.TrimSpace(user.Email), nil
		}
		if phoneVerificationEnabled && strings.TrimSpace(user.Phone) != "" {
			return "sms", strings.TrimSpace(user.Phone), nil
		}
		return "", "", fmt.Errorf("current account uses a manual mfa code")
	}
}

func maskMFATarget(method, target string) string {
	switch method {
	case "email":
		parts := strings.Split(strings.TrimSpace(target), "@")
		if len(parts) != 2 {
			return target
		}
		local := parts[0]
		if len(local) <= 2 {
			local = local[:1] + "***"
		} else {
			local = local[:2] + "***"
		}
		return local + "@" + parts[1]
	case "sms":
		digits := strings.TrimSpace(target)
		if len(digits) <= 7 {
			return digits
		}
		return digits[:3] + "****" + digits[len(digits)-4:]
	case "totp":
		return ""
	default:
		return target
	}
}
