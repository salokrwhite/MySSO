package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/passwordpolicy"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
)

const passwordChangeChallengeTTL = 15 * time.Minute

type PasswordChangeChallengeInfo struct {
	Email           string                `json:"email"`
	MaskedEmail     string                `json:"masked_email"`
	Reason          string                `json:"reason"`
	PasswordAgeDays int                   `json:"password_age_days"`
	MaxAgeDays      int                   `json:"max_age_days"`
	Policy          passwordpolicy.Policy `json:"policy"`
	ExpiresAt       time.Time             `json:"expires_at"`
}

func (s *AuthService) maybeRequirePasswordChange(
	user domain.User,
	policy domain.UserSecurityPolicy,
	loginMethod, acr, ip string,
	clientRisk riskservice.ClientInfo,
	opts postAuthRiskOptions,
) (PasswordLoginResult, bool, error) {
	// Only intercept password-based logins; passwordless methods (Passkey, Magic Link, OTP, QR) are not blocked.
	if strings.TrimSpace(loginMethod) != "password" {
		return PasswordLoginResult{}, false, nil
	}

	pwdPolicy := s.settings.GetPasswordPolicy()
	maxAgeDays := passwordpolicy.ResolveEffectiveMaxAgeDays(s.deps.Store, user, pwdPolicy.MaxAgeDays)
	expired, ageDays := passwordpolicy.IsPasswordExpired(user, maxAgeDays, time.Now().UTC())

	reason := ""
	if policy.ForcePasswordChangeNextLogin {
		reason = "forced"
	} else if expired {
		reason = "expired"
	}
	if reason == "" {
		return PasswordLoginResult{}, false, nil
	}

	now := time.Now().UTC()
	challenge := domain.LoginPasswordChangeChallenge{
		Token:               uuid.NewString(),
		UserID:              user.ID,
		TargetOrgID:         strings.TrimSpace(opts.TargetOrgID),
		ForceOrgMFA:         opts.ForceOrgMFA,
		LoginMethod:         loginMethod,
		ACR:                 acr,
		Reason:              reason,
		PasswordAgeDays:     ageDays,
		MaxAgeDays:          maxAgeDays,
		ClientIP:            strings.TrimSpace(ip),
		RiskClientJSON:      encodeRiskClient(clientRisk),
		RiskStepUpSatisfied: opts.RiskStepUpSatisfied,
		RiskAssessed:        opts.RiskAssessed,
		ExpiresAt:           now.Add(passwordChangeChallengeTTL),
		CreatedAt:           now,
	}
	if err := s.deps.Store.SaveLoginPasswordChangeChallenge(challenge); err != nil {
		return PasswordLoginResult{}, false, err
	}

	return PasswordLoginResult{
		RequiresPasswordChange:       true,
		PasswordChangeChallengeToken: challenge.Token,
		PasswordChangeReason:         challenge.Reason,
		PasswordAgeDays:              challenge.PasswordAgeDays,
		PasswordMaxAgeDays:           challenge.MaxAgeDays,
		User:                         user,
	}, true, nil
}

func (s *AuthService) GetPasswordChangeChallengeInfo(token string) (PasswordChangeChallengeInfo, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return PasswordChangeChallengeInfo{}, fmt.Errorf("password change challenge is invalid or expired")
	}
	challenge, err := s.deps.Store.GetLoginPasswordChangeChallenge(token)
	if err != nil {
		return PasswordChangeChallengeInfo{}, fmt.Errorf("password change challenge is invalid or expired")
	}
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return PasswordChangeChallengeInfo{}, fmt.Errorf("user not found")
	}
	return PasswordChangeChallengeInfo{
		Email:           user.Email,
		MaskedEmail:     user.Email,
		Reason:          challenge.Reason,
		PasswordAgeDays: challenge.PasswordAgeDays,
		MaxAgeDays:      challenge.MaxAgeDays,
		Policy:          s.settings.GetPasswordPolicy(),
		ExpiresAt:       challenge.ExpiresAt,
	}, nil
}

func (s *AuthService) CompletePasswordChangeChallenge(
	token, newPassword, ip, deviceID string,
	binding ...settings.DeviceBindingInput,
) (PasswordLoginResult, error) {
	token = strings.TrimSpace(token)
	newPassword = strings.TrimSpace(newPassword)
	if token == "" || newPassword == "" {
		return PasswordLoginResult{}, fmt.Errorf("challenge token and new password are required")
	}
	attempt := authAttemptAuditContext{
		Kind:       "forced_password_change",
		Identifier: token,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, err
	}

	challenge, err := s.deps.Store.GetLoginPasswordChangeChallenge(token)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "invalid_token"); limitErr != nil {
			return PasswordLoginResult{}, limitErr
		}
		return PasswordLoginResult{}, fmt.Errorf("password change challenge is invalid or expired")
	}

	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return PasswordLoginResult{}, fmt.Errorf("user not found")
	}
	attempt.User = &user
	if user.Status == domain.UserFrozen {
		return PasswordLoginResult{}, loginBlockedByUserStatus(user, "account is frozen")
	}

	pwdPolicy := s.settings.GetPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(newPassword, user.Email, pwdPolicy); err != nil {
		return PasswordLoginResult{}, err
	}
	if err := passwordpolicy.CheckPasswordHistory(s.deps.Store, user.ID, newPassword, user.Password, pwdPolicy.HistoryCount); err != nil {
		return PasswordLoginResult{}, err
	}

	passwordHash, err := security.HashPassword(newPassword)
	if err != nil {
		return PasswordLoginResult{}, err
	}

	now := time.Now().UTC()
	if err := s.deps.Store.ConsumeLoginPasswordChangeChallenge(challenge.Token, now); err != nil {
		return PasswordLoginResult{}, fmt.Errorf("password change challenge is invalid or expired")
	}
	_ = s.deps.Store.DeleteLoginPasswordChangeChallenge(challenge.Token)

	user.Password = passwordHash
	user.PasswordChangedAt = &now
	user.AuthVersion++
	if err := s.deps.Store.UpdateUserAndInvalidateAuth(user); err != nil {
		return PasswordLoginResult{}, err
	}
	passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, passwordHash, pwdPolicy.HistoryCount)
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)

	if err := s.clearForcePasswordChangePolicy(user.ID); err != nil {
		return PasswordLoginResult{}, err
	}

	s.audit.Record(user.ID, user.Role, "user.security_policy.force_password_change_completed", user.ID, map[string]any{
		"reason": challenge.Reason,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.security_policy.force_password_change_completed", user.ID, map[string]any{
		"reason": challenge.Reason,
	})
	s.resetAuthAttempt(attempt)

	return s.continuePostAuthenticationWithRiskOptions(
		user,
		ip,
		challenge.LoginMethod,
		challenge.ACR,
		decodeRiskClient(challenge.RiskClientJSON),
		postAuthRiskOptions{
			RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
			RiskAssessed:        challenge.RiskAssessed,
			RiskAssessedIP:      challenge.ClientIP,
			TargetOrgID:         challenge.TargetOrgID,
			ForceOrgMFA:         challenge.ForceOrgMFA,
		},
		binding...,
	)
}

func (s *AuthService) clearForcePasswordChangePolicy(userID string) error {
	policy, err := s.getUserSecurityPolicy(userID)
	if err != nil {
		return err
	}
	if !policy.ForcePasswordChangeNextLogin {
		return nil
	}
	policy.ForcePasswordChangeNextLogin = false
	return s.saveUserSecurityPolicy(policy)
}
