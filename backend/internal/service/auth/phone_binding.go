package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
)

func (s *AuthService) createPhoneBindingChallengeWithRisk(user domain.User, reason, acr, targetOrgID string, clientRisk riskservice.ClientInfo) (domain.PhoneBindingChallenge, error) {
	challenge := domain.PhoneBindingChallenge{
		Token:          uuid.NewString(),
		UserID:         user.ID,
		Reason:         strings.TrimSpace(reason),
		ACR:            strings.TrimSpace(acr),
		RiskClientJSON: encodeRiskClient(clientRisk),
		TargetOrgID:    strings.TrimSpace(targetOrgID),
		ExpiresAt:      time.Now().UTC().Add(30 * time.Minute),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.deps.Store.SavePhoneBindingChallenge(challenge); err != nil {
		return domain.PhoneBindingChallenge{}, err
	}
	return challenge, nil
}

func (s *AuthService) loadPhoneBindingChallenge(challengeToken string) (domain.PhoneBindingChallenge, domain.User, error) {
	challengeToken = strings.TrimSpace(challengeToken)
	if challengeToken == "" {
		return domain.PhoneBindingChallenge{}, domain.User{}, fmt.Errorf("phone binding challenge token is required")
	}
	challenge, err := s.deps.Store.GetPhoneBindingChallenge(challengeToken)
	if err != nil {
		return domain.PhoneBindingChallenge{}, domain.User{}, fmt.Errorf("phone binding challenge expired or invalid")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return domain.PhoneBindingChallenge{}, domain.User{}, fmt.Errorf("user not found")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return domain.PhoneBindingChallenge{}, domain.User{}, loginBlockedByUserStatus(user, fmt.Sprintf("user status is %s", user.Status))
	}
	return challenge, user, nil
}

func (s *AuthService) enforcePendingPhoneBindingWithRisk(user domain.User, reason, acr, targetOrgID string, clientRisk riskservice.ClientInfo) (PasswordLoginResult, error) {
	if user.Status != domain.UserPending {
		user.Status = domain.UserPending
		if err := s.deps.Store.UpdateUser(user); err != nil {
			return PasswordLoginResult{}, err
		}
	}
	challenge, err := s.createPhoneBindingChallengeWithRisk(user, reason, acr, targetOrgID, clientRisk)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.risk.phone_binding_required", user.ID, map[string]any{
		"reason": reason,
	})
	return PasswordLoginResult{
		RequiresPhoneBinding:       true,
		PhoneBindingChallengeToken: challenge.Token,
		PhoneBindingReason:         reason,
		User:                       user,
	}, nil
}

func (s *AuthService) maybeRequirePhoneBindingBeforeLogin(user domain.User, acr, targetOrgID string, clientRisk riskservice.ClientInfo) (PasswordLoginResult, bool, error) {
	if !s.settings.IsPhoneVerificationEnabled() {
		return PasswordLoginResult{}, false, nil
	}
	policy, err := s.getUserSecurityPolicy(user.ID)
	if err != nil {
		return PasswordLoginResult{}, false, err
	}
	if strings.TrimSpace(user.Phone) != "" {
		if policy.ForcePhoneBindingNextLogin {
			if err := s.clearUserSecurityPolicy(user.ID, true, false, false); err != nil {
				return PasswordLoginResult{}, false, err
			}
		}
		return PasswordLoginResult{}, false, nil
	}
	if policy.ForcePhoneBindingNextLogin {
		result, resultErr := s.enforcePendingPhoneBindingWithRisk(user, adminForcedPhoneBindingReason, acr, targetOrgID, clientRisk)
		return result, true, resultErr
	}
	if user.Status == domain.UserPending {
		result, resultErr := s.enforcePendingPhoneBindingWithRisk(user, "pending_activation", acr, targetOrgID, clientRisk)
		return result, true, resultErr
	}
	return PasswordLoginResult{}, false, nil
}

func (s *AuthService) SendPhoneBindingVerificationCode(challengeToken, phone string) (int, error) {
	if !s.settings.IsPhoneVerificationEnabled() {
		return 0, fmt.Errorf("phone verification is disabled")
	}
	challenge, user, err := s.loadPhoneBindingChallenge(challengeToken)
	if err != nil {
		return 0, err
	}
	policy, err := s.getUserSecurityPolicy(user.ID)
	if err != nil {
		return 0, err
	}
	if (!policy.ForcePhoneBindingNextLogin && user.Status != domain.UserPending) || strings.TrimSpace(user.Phone) != "" {
		return 0, fmt.Errorf("phone binding is not required")
	}
	_ = challenge
	return s.SendSMSVerificationCode(phone, "risk_phone_binding")
}

func (s *AuthService) CompletePhoneBinding(challengeToken, phone, code, ip, deviceID string, binding ...settings.DeviceBindingInput) (PasswordLoginResult, error) {
	if !s.settings.IsPhoneVerificationEnabled() {
		return PasswordLoginResult{}, fmt.Errorf("phone verification is disabled")
	}
	challenge, user, err := s.loadPhoneBindingChallenge(challengeToken)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	phone = strings.TrimSpace(phone)
	code = strings.TrimSpace(code)
	if phone == "" || code == "" {
		return PasswordLoginResult{}, fmt.Errorf("phone and verification code are required")
	}
	policy, err := s.getUserSecurityPolicy(user.ID)
	if err != nil {
		return PasswordLoginResult{}, err
	}
	if (!policy.ForcePhoneBindingNextLogin && user.Status != domain.UserPending) || strings.TrimSpace(user.Phone) != "" {
		return PasswordLoginResult{}, fmt.Errorf("phone binding is not required")
	}
	if _, err := s.deps.Store.FindUserByPhone(phone); err == nil {
		return PasswordLoginResult{}, fmt.Errorf("phone already bound")
	}
	attempt := authAttemptAuditContext{
		Kind:       "sms_code_verify",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}
	verification, err := s.deps.Store.GetSMSVerificationCode(phone, "risk_phone_binding", code)
	if err != nil {
		_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(phone, "risk_phone_binding", 5)
		if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("invalid or expired phone verification code")
	}
	if err := s.deps.Store.ConsumeSMSVerificationCode(verification.ID); err != nil {
		return PasswordLoginResult{}, err
	}
	if err := s.deps.Store.ConsumePhoneBindingChallenge(challenge.Token, time.Now().UTC()); err != nil {
		return PasswordLoginResult{}, err
	}
	_ = s.deps.Store.DeletePhoneBindingChallenge(challenge.Token)
	s.resetAuthAttempt(attempt)
	user.Phone = phone
	user.Status = domain.UserActive
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return PasswordLoginResult{}, err
	}
	if err := s.clearUserSecurityPolicy(user.ID, true, false, false); err != nil {
		return PasswordLoginResult{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.risk.phone_bound", user.ID, map[string]any{
		"reason": challenge.Reason,
	})
	return s.continuePostAuthenticationWithRiskOptions(user, ip, deriveLoginMethodFromACR(challenge.ACR), challenge.ACR, decodeRiskClient(challenge.RiskClientJSON), postAuthRiskOptions{TargetOrgID: challenge.TargetOrgID}, binding...)
}
