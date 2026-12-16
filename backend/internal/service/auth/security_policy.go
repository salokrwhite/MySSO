package auth

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store"
)

const (
	adminForcedPhoneBindingReason = "admin_force_phone_binding"
	loginStepUpChallengeTTL       = 10 * time.Minute
	mfaEnrollmentChallengeTTL     = 15 * time.Minute
)

type postAuthRiskOptions struct {
	RiskStepUpSatisfied  bool
	RiskCaptchaSatisfied bool
	RiskCaptchaAllowed   bool
	RiskAssessed         bool
	RiskAssessedIP       string
	TargetOrgID          string
	ForceOrgMFA          bool
}

func (s *AuthService) ContinuePostAuthenticationWithOrgAndRisk(user domain.User, ip, loginMethod, acr, targetOrgID string, forceOrgMFA bool, clientRisk riskservice.ClientInfo, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	return s.continuePostAuthenticationWithRiskOptions(user, ip, loginMethod, acr, clientRisk, postAuthRiskOptions{
		TargetOrgID: strings.TrimSpace(targetOrgID),
		ForceOrgMFA: forceOrgMFA,
	}, binding...)
}

type PasswordLoginRiskOptions struct {
	CaptchaSatisfied bool
}

func DefaultUserSecurityPolicy(userID string) domain.UserSecurityPolicy {
	now := time.Now().UTC()
	return domain.UserSecurityPolicy{
		UserID:          strings.TrimSpace(userID),
		LoginStepUpMode: domain.LoginStepUpModeNone,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

func (s *AuthService) getUserSecurityPolicy(userID string) (domain.UserSecurityPolicy, error) {
	policy, err := s.deps.Store.GetUserSecurityPolicy(userID)
	if err != nil {
		if err == store.ErrNotFound {
			return DefaultUserSecurityPolicy(userID), nil
		}
		return domain.UserSecurityPolicy{}, err
	}
	if policy.LoginStepUpMode == "" {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	return policy, nil
}

func (s *AuthService) saveUserSecurityPolicy(policy domain.UserSecurityPolicy) error {
	if policy.LoginStepUpMode == "" {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	if policy.CreatedAt.IsZero() {
		policy.CreatedAt = time.Now().UTC()
	}
	policy.UpdatedAt = time.Now().UTC()
	return s.deps.Store.UpsertUserSecurityPolicy(policy)
}

func (s *AuthService) clearUserSecurityPolicy(userID string, clearPhone, clearStepUp, clearMFA bool) error {
	policy, err := s.getUserSecurityPolicy(userID)
	if err != nil {
		return err
	}
	changed := false
	if clearPhone && policy.ForcePhoneBindingNextLogin {
		policy.ForcePhoneBindingNextLogin = false
		changed = true
	}
	if clearStepUp && policy.LoginStepUpMode != domain.LoginStepUpModeNone {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
		changed = true
	}
	if clearMFA && policy.ForceMFAEnrollmentNextLogin {
		policy.ForceMFAEnrollmentNextLogin = false
		changed = true
	}
	if !changed {
		return nil
	}
	return s.saveUserSecurityPolicy(policy)
}

func deriveLoginMethodFromACR(acr string) string {
	acr = strings.TrimSpace(acr)
	switch {
	case strings.Contains(acr, "passkey"):
		return "passkey"
	case strings.Contains(acr, "email-otp"):
		return "email_otp"
	case strings.Contains(acr, "sms-otp"):
		return "sms_otp"
	case strings.Contains(acr, "magic-link"):
		return "magic_link"
	default:
		return "password"
	}
}

func (s *AuthService) continuePostAuthenticationWithRisk(user domain.User, ip, loginMethod, acr string, clientRisk riskservice.ClientInfo, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	return s.continuePostAuthenticationWithRiskOptions(user, ip, loginMethod, acr, clientRisk, postAuthRiskOptions{}, binding...)
}

func (s *AuthService) applySessionTargetOrg(session domain.Session, user domain.User, requestedOrgID string) domain.Session {
	targetOrgID := strings.TrimSpace(requestedOrgID)
	if user.AccountType == domain.AccountTypeManaged && strings.TrimSpace(user.HomeOrgID) != "" {
		targetOrgID = strings.TrimSpace(user.HomeOrgID)
	}
	if targetOrgID == "" || session.Token == "" {
		return session
	}
	orgItem, err := s.deps.Store.GetOrganization(targetOrgID)
	if err != nil || orgItem.Status != domain.OrgStatusActive {
		return session
	}
	member, mErr := s.deps.Store.GetOrgMember(targetOrgID, user.ID)
	if mErr != nil || member.Status != domain.OrgMemberActive {
		return session
	}
	if orgItem.Settings.RequireMFA && !authutil.SessionSatisfiesOrgMFA(s.deps.Store, user, session.ACR) {
		return session
	}
	if err := s.deps.Store.UpdateSessionActiveOrg(session.Token, targetOrgID); err == nil {
		session.ActiveOrgID = targetOrgID
	}
	return session
}

func (s *AuthService) continuePostAuthenticationWithRiskOptions(user domain.User, ip, loginMethod, acr string, clientRisk riskservice.ClientInfo, opts postAuthRiskOptions, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	if err := s.enforceLoginAccessPolicy(user, opts.TargetOrgID, ip, time.Now().UTC()); err != nil {
		return PasswordLoginResult{}, err
	}
	if !opts.ForceOrgMFA && strings.TrimSpace(opts.TargetOrgID) != "" {
		if targetOrg, orgErr := s.deps.Store.GetOrganization(strings.TrimSpace(opts.TargetOrgID)); orgErr == nil && targetOrg.Status == domain.OrgStatusActive && targetOrg.Settings.RequireMFA {
			opts.ForceOrgMFA = true
		}
	}
	if result, enforced, err := s.maybeRequirePhoneBindingBeforeLogin(user, acr, opts.TargetOrgID, clientRisk); err != nil {
		return PasswordLoginResult{}, err
	} else if enforced {
		return result, nil
	}
	policy, err := s.getUserSecurityPolicy(user.ID)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	if result, enforced, err := s.maybeRequireLoginStepUp(user, policy, loginMethod, acr, opts.TargetOrgID, clientRisk); err != nil {
		return PasswordLoginResult{}, err
	} else if enforced {
		return result, nil
	}
	var (
		hasRiskAssessment bool
		finalAssessment   riskservice.Assessment
		finalDeviceKeyID  string
	)
	if s.risk != nil {
		isAdmin := user.Role == domain.RoleAdmin
		device := settings.DeviceBindingInput{}
		if len(binding) > 0 {
			device = binding[0]
		}
		finalDeviceKeyID = device.KeyID
		assessment, err := s.risk.AssessLogin(riskservice.LoginParams{
			UserID:      user.ID,
			IP:          ip,
			DeviceKeyID: device.KeyID,
			Client:      clientRisk,
		})
		if err != nil {
			s.audit.Record(user.ID, user.Role, "risk.login_assessment_error", user.ID, map[string]any{"error": err.Error(), "ip": ip})
			if isAdmin {
				assessment = riskservice.Assessment{Score: 0, Level: riskservice.LevelHigh, Action: riskservice.ActionStepUp, Message: "Additional verification is required"}
			} else {
				assessment := riskservice.Assessment{Score: 100, Level: riskservice.LevelCritical, Action: riskservice.ActionBlock, Message: "Risk assessment is unavailable"}
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return PasswordLoginResult{User: user, RiskLevel: assessment.Level, RiskAction: assessment.Action, RiskMessage: assessment.Message, RiskScore: assessment.Score}, fmt.Errorf("access_denied")
			}
		}
		riskConfig := s.risk.Config()
		if assessment.Action == riskservice.ActionBlock {
			if isAdmin {
				if opts.RiskStepUpSatisfied {
					assessment.Action = riskservice.ActionAllow
					assessment.Message = ""
					_ = s.risk.TrustDeviceAfterVerification(user.ID, clientRisk.Fingerprint, "admin_step_up_completed")
				} else {
					assessment.Action = riskservice.ActionStepUp
					assessment.Message = "Additional verification is required"
				}
			} else if !riskBlockCanUseStepUp(assessment) {
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return PasswordLoginResult{User: user, RiskLevel: assessment.Level, RiskAction: assessment.Action, RiskMessage: assessment.Message, RiskScore: assessment.Score}, fmt.Errorf("access_denied")
			} else if opts.RiskStepUpSatisfied && riskConfig.AllowBlockStepUp {
				assessment.Action = riskservice.ActionAllow
				assessment.Message = ""
				_ = s.risk.TrustDeviceAfterVerification(user.ID, clientRisk.Fingerprint, "block_step_up_completed")
			} else if !riskConfig.AllowBlockStepUp {
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return PasswordLoginResult{User: user, RiskLevel: assessment.Level, RiskAction: assessment.Action, RiskMessage: assessment.Message, RiskScore: assessment.Score}, fmt.Errorf("access_denied")
			} else {
				assessment.Action = riskservice.ActionStepUp
				assessment.Message = "Strong verification is required"
			}
		}
		if assessment.Action == riskservice.ActionCaptcha && opts.RiskCaptchaSatisfied {
			assessment.Action = riskservice.ActionAllow
			assessment.Message = ""
		}
		if assessment.Action == riskservice.ActionCaptcha && !opts.RiskCaptchaSatisfied {
			if !opts.RiskCaptchaAllowed || s.settings == nil || !s.settings.GetCaptchaSettings().Enabled {
				assessment.Action = riskservice.ActionStepUp
				assessment.Message = "Additional verification is required"
			} else {
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return PasswordLoginResult{User: user, RiskLevel: assessment.Level, RiskAction: assessment.Action, RiskMessage: assessment.Message, RiskScore: assessment.Score}, ErrCaptchaRequired
			}
		}
		if assessment.Action == riskservice.ActionStepUp {
			policy.LoginStepUpMode = bestRiskStepUpMode(user)
		}
		if assessment.Action != riskservice.ActionAllow && !opts.RiskStepUpSatisfied {
			if result, enforced, err := s.maybeRequireLoginStepUp(user, policy, loginMethod, acr, opts.TargetOrgID, clientRisk); err != nil {
				return PasswordLoginResult{}, err
			} else if enforced {
				result.RiskLevel = assessment.Level
				result.RiskAction = assessment.Action
				result.RiskMessage = assessment.Message
				result.RiskScore = assessment.Score
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return result, nil
			}
			if isAdmin {
				s.audit.Record(user.ID, user.Role, "risk.admin_step_up_unavailable", user.ID, map[string]any{"ip": ip, "score": assessment.Score, "level": assessment.Level})
				assessment.Action = riskservice.ActionAllow
				assessment.Message = ""
			} else {
				assessment.Action = riskservice.ActionBlock
				assessment.Message = "Additional verification is unavailable"
				s.risk.RecordLogin(user.ID, ip, device.KeyID, clientRisk, assessment, false)
				return PasswordLoginResult{User: user, RiskLevel: assessment.Level, RiskAction: assessment.Action, RiskMessage: assessment.Message, RiskScore: assessment.Score}, fmt.Errorf("access_denied")
			}
		}
		if assessment.Action != riskservice.ActionAllow && opts.RiskStepUpSatisfied {
			assessment.Action = riskservice.ActionAllow
			assessment.Message = ""
			if !(opts.RiskAssessed && strings.TrimSpace(opts.RiskAssessedIP) == strings.TrimSpace(ip)) {
				_ = s.risk.TrustDeviceAfterVerification(user.ID, clientRisk.Fingerprint, "login_step_up_completed")
			}
		}
		hasRiskAssessment = true
		finalAssessment = assessment
	}
	nextOpts := opts
	if hasRiskAssessment {
		nextOpts.RiskAssessed = true
		nextOpts.RiskAssessedIP = strings.TrimSpace(ip)
	}
	if result, enforced, err := s.maybeRequirePasswordChange(user, policy, loginMethod, acr, ip, clientRisk, nextOpts); err != nil {
		return PasswordLoginResult{}, err
	} else if enforced {
		return result, nil
	}
	if result, enforced, err := s.maybeRequireMFAEnrollment(user, policy, loginMethod, acr, ip, clientRisk, nextOpts); err != nil {
		return PasswordLoginResult{}, err
	} else if enforced {
		return result, nil
	}
	if user.DeletionScheduledAt != nil {
		challenge, err := s.createDeletionLoginChallengeWithRisk(user, acr, opts.TargetOrgID, clientRisk)
		if err != nil {
			return PasswordLoginResult{}, err
		}
		return PasswordLoginResult{
			RequiresDeletionConfirmation: true,
			DeletionChallengeToken:       challenge.Token,
			DeletionScheduledAt:          &challenge.DeletionScheduledAt,
			User:                         user,
		}, nil
	}
	sessionPolicy := s.settings.GetSessionPolicy()
	session, updatedUser, err := createLoginSessionWithMeta(s.deps, s.audit, user, ip, acr, clientRisk.UserAgent, clientRisk.ClientType, sessionPolicy.AbsoluteTTL, binding...)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	if sessionPolicy.MaxConcurrentPerUser > 0 {
		enforceMaxConcurrentSessions(s, updatedUser.ID, session.Token, sessionPolicy.MaxConcurrentPerUser, time.Now().UTC())
	}
	if s.risk != nil && hasRiskAssessment {
		s.risk.RecordLogin(user.ID, ip, finalDeviceKeyID, clientRisk, finalAssessment, true)
	}
	session = s.applySessionTargetOrg(session, updatedUser, opts.TargetOrgID)
	return PasswordLoginResult{Session: session, User: updatedUser}, nil
}

func bestRiskStepUpMode(user domain.User) domain.LoginStepUpMode {
	hasEmail := strings.TrimSpace(user.Email) != ""
	hasPhone := strings.TrimSpace(user.Phone) != ""
	if hasEmail && hasPhone {
		return domain.LoginStepUpModeEmailAndSMS
	}
	if hasEmail {
		return domain.LoginStepUpModeEmail
	}
	if hasPhone {
		return domain.LoginStepUpModeSMS
	}
	return domain.LoginStepUpModeNone
}

func riskBlockCanUseStepUp(assessment riskservice.Assessment) bool {
	for _, signal := range assessment.Signals {
		switch strings.TrimSpace(signal.Name) {
		case "ip_blacklisted":
			return false
		}
	}
	return true
}

func (s *AuthService) maybeRequireLoginStepUp(user domain.User, policy domain.UserSecurityPolicy, loginMethod, acr, targetOrgID string, clientRisk ...riskservice.ClientInfo) (PasswordLoginResult, bool, error) {
	phoneEnabled := s.settings == nil || s.settings.IsPhoneVerificationEnabled()
	effectiveMode, err := resolveStepUpModeForUser(user, policy.LoginStepUpMode, phoneEnabled)
	if err != nil {
		return PasswordLoginResult{}, false, err
	}
	if effectiveMode == domain.LoginStepUpModeNone {
		return PasswordLoginResult{}, false, nil
	}
	riskSnapshot := riskservice.ClientInfo{}
	if len(clientRisk) > 0 {
		riskSnapshot = clientRisk[0]
	}
	challenge, err := s.createLoginStepUpChallengeWithRisk(user, loginMethod, acr, targetOrgID, effectiveMode, riskSnapshot)
	if err != nil {
		return PasswordLoginResult{}, false, err
	}
	return PasswordLoginResult{
		RequiresStepUpVerification: true,
		StepUpChallengeToken:       challenge.Token,
		StepUpMode:                 string(challenge.EffectiveMode),
		MaskedEmailTarget:          maskMFATarget("email", challenge.EmailTarget),
		MaskedPhoneTarget:          maskMFATarget("sms", challenge.PhoneTarget),
		User:                       user,
	}, true, nil
}

func (s *AuthService) maybeRequireMFAEnrollment(user domain.User, policy domain.UserSecurityPolicy, loginMethod, acr, ip string, clientRisk riskservice.ClientInfo, opts postAuthRiskOptions) (PasswordLoginResult, bool, error) {
	if !policy.ForceMFAEnrollmentNextLogin && !opts.ForceOrgMFA {
		return PasswordLoginResult{}, false, nil
	}
	if !policy.ForceMFAEnrollmentNextLogin && opts.ForceOrgMFA && authutil.IsMultiFactorOrPasskeyACR(acr) {
		return PasswordLoginResult{}, false, nil
	}
	if !authutil.SupportsUserMFA(user) {
		if err := s.clearUserSecurityPolicy(user.ID, false, false, true); err != nil {
			return PasswordLoginResult{}, false, err
		}
		return PasswordLoginResult{}, false, nil
	}
	if authutil.EffectiveUserMFAEnabled(user) {
		if err := s.clearUserSecurityPolicy(user.ID, false, false, true); err != nil {
			return PasswordLoginResult{}, false, err
		}
		return PasswordLoginResult{}, false, nil
	}
	totpEnabled := s.settings == nil || s.settings.IsTOTPMFAEnabled()
	phoneEnabled := s.settings == nil || s.settings.IsPhoneVerificationEnabled()
	methods := AvailableMFAEnrollmentMethods(user, totpEnabled, phoneEnabled)
	if len(methods) == 0 {
		return PasswordLoginResult{}, false, fmt.Errorf("no available mfa method for current account")
	}
	challenge := domain.LoginMFAEnrollmentChallenge{
		Token:               uuid.NewString(),
		UserID:              user.ID,
		LoginMethod:         loginMethod,
		ACR:                 acr,
		ClientIP:            strings.TrimSpace(ip),
		RiskClientJSON:      encodeRiskClient(clientRisk),
		RiskStepUpSatisfied: opts.RiskStepUpSatisfied,
		RiskAssessed:        opts.RiskAssessed,
		TargetOrgID:         strings.TrimSpace(opts.TargetOrgID),
		ExpiresAt:           time.Now().UTC().Add(mfaEnrollmentChallengeTTL),
		CreatedAt:           time.Now().UTC(),
	}
	if err := s.deps.Store.SaveLoginMFAEnrollmentChallenge(challenge); err != nil {
		return PasswordLoginResult{}, false, err
	}
	return PasswordLoginResult{
		RequiresMFAEnrollmentSetup:  true,
		MFAEnrollmentChallengeToken: challenge.Token,
		AvailableMFAMethods:         methods,
		User:                        user,
	}, true, nil
}

func resolveStepUpModeForUser(user domain.User, desired domain.LoginStepUpMode, phoneVerificationEnabled bool) (domain.LoginStepUpMode, error) {
	switch desired {
	case "", domain.LoginStepUpModeNone:
		return domain.LoginStepUpModeNone, nil
	case domain.LoginStepUpModeEmail:
		if strings.TrimSpace(user.Email) == "" {
			return domain.LoginStepUpModeNone, fmt.Errorf("no available login verification target for current account")
		}
		return domain.LoginStepUpModeEmail, nil
	case domain.LoginStepUpModeSMS:
		if !phoneVerificationEnabled || strings.TrimSpace(user.Phone) == "" {
			if strings.TrimSpace(user.Email) != "" {
				return domain.LoginStepUpModeEmail, nil
			}
			if !phoneVerificationEnabled {
				return domain.LoginStepUpModeNone, nil
			}
			return domain.LoginStepUpModeNone, fmt.Errorf("no available login verification target for current account")
		}
		return domain.LoginStepUpModeSMS, nil
	case domain.LoginStepUpModeEmailAndSMS:
		hasEmail := strings.TrimSpace(user.Email) != ""
		hasPhone := phoneVerificationEnabled && strings.TrimSpace(user.Phone) != ""
		switch {
		case hasEmail && hasPhone:
			return domain.LoginStepUpModeEmailAndSMS, nil
		case hasEmail:
			return domain.LoginStepUpModeEmail, nil
		case hasPhone:
			return domain.LoginStepUpModeSMS, nil
		default:
			if !phoneVerificationEnabled {
				return domain.LoginStepUpModeNone, nil
			}
			return domain.LoginStepUpModeNone, fmt.Errorf("no available login verification target for current account")
		}
	default:
		return domain.LoginStepUpModeNone, fmt.Errorf("unsupported login step-up mode")
	}
}

func AvailableMFAEnrollmentMethods(user domain.User, flags ...bool) []string {
	if !authutil.SupportsUserMFA(user) {
		return nil
	}
	allowTOTP := true
	if len(flags) > 0 {
		allowTOTP = flags[0]
	}
	allowSMS := true
	if len(flags) > 1 {
		allowSMS = flags[1]
	}
	items := make([]string, 0, 3)
	if strings.TrimSpace(user.Email) != "" {
		items = append(items, "email")
	}
	if allowSMS && strings.TrimSpace(user.Phone) != "" {
		items = append(items, "sms")
	}
	if allowTOTP {
		items = append(items, "totp")
	}
	return items
}

func (s *AuthService) createLoginStepUpChallengeWithRisk(user domain.User, loginMethod, acr, targetOrgID string, effectiveMode domain.LoginStepUpMode, clientRisk riskservice.ClientInfo) (domain.LoginStepUpChallenge, error) {
	challenge := domain.LoginStepUpChallenge{
		Token:          uuid.NewString(),
		UserID:         user.ID,
		LoginMethod:    strings.TrimSpace(loginMethod),
		ACR:            strings.TrimSpace(acr),
		EffectiveMode:  effectiveMode,
		EmailTarget:    strings.TrimSpace(user.Email),
		PhoneTarget:    strings.TrimSpace(user.Phone),
		RiskClientJSON: encodeRiskClient(clientRisk),
		TargetOrgID:    strings.TrimSpace(targetOrgID),
		ExpiresAt:      time.Now().UTC().Add(loginStepUpChallengeTTL),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.deps.Store.SaveLoginStepUpChallenge(challenge); err != nil {
		return domain.LoginStepUpChallenge{}, err
	}
	return challenge, nil
}

func (s *AuthService) loadLoginStepUpChallenge(token string) (domain.LoginStepUpChallenge, domain.User, error) {
	challenge, err := s.deps.Store.GetLoginStepUpChallenge(strings.TrimSpace(token))
	if err != nil {
		return domain.LoginStepUpChallenge{}, domain.User{}, fmt.Errorf("login step-up challenge expired or invalid")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return domain.LoginStepUpChallenge{}, domain.User{}, fmt.Errorf("user not found")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return domain.LoginStepUpChallenge{}, domain.User{}, loginBlockedByUserStatus(user, fmt.Sprintf("user status is %s", user.Status))
	}
	return challenge, user, nil
}

func (s *AuthService) loadLoginMFAEnrollmentChallenge(token string) (domain.LoginMFAEnrollmentChallenge, domain.User, error) {
	challenge, err := s.deps.Store.GetLoginMFAEnrollmentChallenge(strings.TrimSpace(token))
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, domain.User{}, fmt.Errorf("mfa enrollment challenge expired or invalid")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, domain.User{}, fmt.Errorf("user not found")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return domain.LoginMFAEnrollmentChallenge{}, domain.User{}, loginBlockedByUserStatus(user, fmt.Sprintf("user status is %s", user.Status))
	}
	return challenge, user, nil
}

func (s *AuthService) SendLoginStepUpCode(challengeToken, channel string) (int, string, error) {
	challenge, _, err := s.loadLoginStepUpChallenge(challengeToken)
	if err != nil {
		return 0, "", err
	}
	channel = strings.TrimSpace(channel)
	switch channel {
	case "email":
		if challenge.EffectiveMode != domain.LoginStepUpModeEmail && challenge.EffectiveMode != domain.LoginStepUpModeEmailAndSMS {
			return 0, "", fmt.Errorf("email login step-up is not required")
		}
		cooldownSeconds, err := s.SendEmailVerificationCode(challenge.EmailTarget, "", "login_step_up")
		return cooldownSeconds, maskMFATarget("email", challenge.EmailTarget), err
	case "sms":
		if challenge.EffectiveMode != domain.LoginStepUpModeSMS && challenge.EffectiveMode != domain.LoginStepUpModeEmailAndSMS {
			return 0, "", fmt.Errorf("sms login step-up is not required")
		}
		cooldownSeconds, err := s.SendSMSVerificationCode(challenge.PhoneTarget, "login_step_up")
		return cooldownSeconds, maskMFATarget("sms", challenge.PhoneTarget), err
	default:
		return 0, "", fmt.Errorf("unsupported login step-up channel")
	}
}

func (s *AuthService) SendLoginMFAEnrollmentCode(challengeToken, method string) (int, string, error) {
	challenge, user, err := s.loadLoginMFAEnrollmentChallenge(challengeToken)
	if err != nil {
		return 0, "", err
	}
	_ = challenge
	method = strings.TrimSpace(method)
	switch method {
	case "email":
		if strings.TrimSpace(user.Email) == "" {
			return 0, "", fmt.Errorf("email is not bound")
		}
		cooldownSeconds, err := s.SendEmailVerificationCode(user.Email, user.Country, "login_mfa_enrollment")
		return cooldownSeconds, maskMFATarget("email", user.Email), err
	case "sms":
		if s.settings != nil && !s.settings.IsPhoneVerificationEnabled() {
			return 0, "", fmt.Errorf("phone verification is disabled")
		}
		if strings.TrimSpace(user.Phone) == "" {
			return 0, "", fmt.Errorf("phone is not bound")
		}
		cooldownSeconds, err := s.SendSMSVerificationCode(user.Phone, "login_mfa_enrollment")
		return cooldownSeconds, maskMFATarget("sms", user.Phone), err
	default:
		return 0, "", fmt.Errorf("unsupported mfa method")
	}
}

func (s *AuthService) CompleteLoginStepUp(challengeToken, emailOTP, smsOTP, ip, deviceID string, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	challenge, user, err := s.loadLoginStepUpChallenge(challengeToken)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	attempt := authAttemptAuditContext{
		Kind:       "login_step_up",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	switch challenge.EffectiveMode {
	case domain.LoginStepUpModeEmail:
		if err := s.verifyLoginStepUpEmail(challenge.EmailTarget, emailOTP); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
	case domain.LoginStepUpModeSMS:
		if err := s.verifyLoginStepUpSMS(challenge.PhoneTarget, smsOTP); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
	case domain.LoginStepUpModeEmailAndSMS:
		if err := s.verifyLoginStepUpEmail(challenge.EmailTarget, emailOTP); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
		if err := s.verifyLoginStepUpSMS(challenge.PhoneTarget, smsOTP); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
	default:
		return PasswordLoginResult{}, fmt.Errorf("unsupported login step-up mode")
	}
	if err := s.deps.Store.ConsumeLoginStepUpChallenge(challenge.Token, time.Now().UTC()); err != nil {
		return PasswordLoginResult{}, err
	}
	_ = s.deps.Store.DeleteLoginStepUpChallenge(challenge.Token)
	if err := s.clearUserSecurityPolicy(user.ID, false, true, false); err != nil {
		return PasswordLoginResult{}, err
	}
	s.resetAuthAttempt(attempt)
	return s.continuePostAuthenticationWithRiskOptions(user, ip, challenge.LoginMethod, challenge.ACR, decodeRiskClient(challenge.RiskClientJSON), postAuthRiskOptions{RiskStepUpSatisfied: true, TargetOrgID: challenge.TargetOrgID}, binding...)
}

func (s *AuthService) CompleteForcedMFAEnrollmentWithTOTP(challengeToken, method, otp, totpSetupToken, ip, deviceID string, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	challenge, user, err := s.loadLoginMFAEnrollmentChallenge(challengeToken)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	method = strings.ToLower(strings.TrimSpace(method))
	otp = strings.TrimSpace(otp)
	if method != "email" && method != "sms" && method != "totp" {
		return PasswordLoginResult{}, fmt.Errorf("unsupported mfa method")
	}
	if method == "email" && strings.TrimSpace(user.Email) == "" {
		return PasswordLoginResult{}, fmt.Errorf("email is not bound")
	}
	if method == "sms" {
		if s.settings != nil && !s.settings.IsPhoneVerificationEnabled() {
			return PasswordLoginResult{}, fmt.Errorf("phone verification is disabled")
		}
		if strings.TrimSpace(user.Phone) == "" {
			return PasswordLoginResult{}, fmt.Errorf("phone is not bound")
		}
	}
	if method == "totp" && s.settings != nil && !s.settings.IsTOTPMFAEnabled() {
		return PasswordLoginResult{}, fmt.Errorf("totp mfa is disabled")
	}
	if !authutil.SupportsUserMFA(user) {
		return PasswordLoginResult{}, fmt.Errorf("mfa is disabled for admin accounts")
	}
	attempt := authAttemptAuditContext{
		Kind:       "login_mfa_enrollment",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	var recoveryCodes []string
	switch method {
	case "email":
		if err := s.verifyLoginMFAEnrollmentEmail(user.Email, otp); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
		user.MFASecret = ""
		user.MFARecoveryCodeHashes = nil
		user.MFARecoveryCodesRemaining = 0
		user.TOTPLastStep = 0
	case "sms":
		if err := s.verifyLoginMFAEnrollmentSMS(user.Phone, otp); err != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, err
		}
		user.MFASecret = ""
		user.MFARecoveryCodeHashes = nil
		user.MFARecoveryCodesRemaining = 0
		user.TOTPLastStep = 0
	case "totp":
		encryptedSecret, matchedStep, plainCodes, codeHashes, tErr := s.verifyAndFinalizeLoginTOTPEnrollment(challenge.Token, totpSetupToken, otp)
		if tErr != nil {
			if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
				return PasswordLoginResult{}, limitErr
			}
			return PasswordLoginResult{}, tErr
		}
		user.MFASecret = encryptedSecret
		user.MFARecoveryCodeHashes = codeHashes
		user.MFARecoveryCodesRemaining = len(codeHashes)
		user.TOTPLastStep = matchedStep
		recoveryCodes = plainCodes
	}
	if err := s.deps.Store.ConsumeLoginMFAEnrollmentChallenge(challenge.Token, time.Now().UTC()); err != nil {
		return PasswordLoginResult{}, err
	}
	_ = s.deps.Store.DeleteLoginMFAEnrollmentChallenge(challenge.Token)
	user.MFAEnabled = true
	user.MFAMethod = method
	user.AuthVersion++
	if err := s.deps.Store.UpdateUserAndInvalidateAuth(user); err != nil {
		return PasswordLoginResult{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	if err := s.clearUserSecurityPolicy(user.ID, false, false, true); err != nil {
		return PasswordLoginResult{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.security_policy.force_mfa_enrollment_completed", user.ID, map[string]any{
		"method": method,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.security_policy.force_mfa_enrollment_completed", user.ID, map[string]any{
		"method": method,
	})
	s.resetAuthAttempt(attempt)
	enrolledACR := strings.TrimSpace(challenge.ACR)
	if enrolledACR == "" {
		enrolledACR = "urn:mysso:acr:password+mfa"
	} else if !authutil.IsMultiFactorOrPasskeyACR(enrolledACR) {
		enrolledACR += "+mfa"
	}
	result, err := s.continuePostAuthenticationWithRiskOptions(user, ip, challenge.LoginMethod, enrolledACR, decodeRiskClient(challenge.RiskClientJSON), postAuthRiskOptions{
		RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
		RiskAssessed:        challenge.RiskAssessed,
		RiskAssessedIP:      challenge.ClientIP,
		TargetOrgID:         challenge.TargetOrgID,
	}, binding...)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	if len(recoveryCodes) > 0 {
		result.RecoveryCodes = recoveryCodes
	}
	return result, nil
}

func (s *AuthService) verifyLoginMFAEnrollmentEmail(email, otp string) error {
	target := strings.TrimSpace(email)
	verification, err := s.deps.Store.GetEmailVerificationCode(target, "login_mfa_enrollment", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(target, "login_mfa_enrollment", 5)
		return fmt.Errorf("invalid mfa enrollment verification code")
	}
	return s.deps.Store.ConsumeEmailVerificationCode(verification.ID)
}

func (s *AuthService) verifyLoginMFAEnrollmentSMS(phone, otp string) error {
	target := strings.TrimSpace(phone)
	verification, err := s.deps.Store.GetSMSVerificationCode(target, "login_mfa_enrollment", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(target, "login_mfa_enrollment", 5)
		return fmt.Errorf("invalid mfa enrollment verification code")
	}
	return s.deps.Store.ConsumeSMSVerificationCode(verification.ID)
}

func (s *AuthService) verifyLoginStepUpEmail(email, otp string) error {
	target := strings.TrimSpace(email)
	verification, err := s.deps.Store.GetEmailVerificationCode(target, "login_step_up", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(target, "login_step_up", 5)
		return fmt.Errorf("invalid login step-up verification code")
	}
	return s.deps.Store.ConsumeEmailVerificationCode(verification.ID)
}

func (s *AuthService) verifyLoginStepUpSMS(phone, otp string) error {
	target := strings.TrimSpace(phone)
	verification, err := s.deps.Store.GetSMSVerificationCode(target, "login_step_up", strings.TrimSpace(otp))
	if err != nil {
		_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(target, "login_step_up", 5)
		return fmt.Errorf("invalid login step-up verification code")
	}
	return s.deps.Store.ConsumeSMSVerificationCode(verification.ID)
}

func encodeRiskClient(client riskservice.ClientInfo) string {
	client = normalizeRiskClient(client)
	data, err := json.Marshal(client)
	if err != nil {
		return ""
	}
	return string(data)
}

func decodeRiskClient(raw string) riskservice.ClientInfo {
	if strings.TrimSpace(raw) == "" {
		return riskservice.ClientInfo{}
	}
	var client riskservice.ClientInfo
	if err := json.Unmarshal([]byte(raw), &client); err != nil {
		return riskservice.ClientInfo{}
	}
	return normalizeRiskClient(client)
}

func normalizeRiskClient(client riskservice.ClientInfo) riskservice.ClientInfo {
	client.Score = 0
	client.Level = ""
	client.Fingerprint = strings.TrimSpace(client.Fingerprint)
	client.ClientType = strings.TrimSpace(client.ClientType)
	client.UserAgent = strings.TrimSpace(client.UserAgent)
	seen := map[string]struct{}{}
	signals := make([]string, 0, len(client.Signals))
	for _, signal := range client.Signals {
		signal = strings.TrimSpace(signal)
		if signal == "" {
			continue
		}
		if _, ok := seen[signal]; ok {
			continue
		}
		seen[signal] = struct{}{}
		signals = append(signals, signal)
		if len(signals) >= 32 {
			break
		}
	}
	client.Signals = signals
	return client
}
