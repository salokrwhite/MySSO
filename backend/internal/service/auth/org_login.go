package auth

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/orgdomain"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
)

func (s *AuthService) OrgPasswordLoginWithRisk(
	mode, orgSlug, email, password, ip, deviceID string,
	verifyMFACaptcha func() error,
	clientRisk riskservice.ClientInfo,
	riskOptions PasswordLoginRiskOptions,
	binding ...settings.DeviceBindingInput,
) (PasswordLoginResult, domain.Organization, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	orgSlug = strings.ToLower(strings.TrimSpace(orgSlug))
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)

	if email == "" || password == "" {
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("email and password are required")
	}

	var (
		targetOrg domain.Organization
		orgErr    error
	)
	switch mode {
	case "email_domain":
		var found bool
		targetOrg, found = orgdomain.FindActiveOrgByEmailDomain(s.deps.Store, email)
		if !found {
			return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("organization not found for email domain")
		}
	default:
		if orgSlug == "" {
			return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("organization slug is required")
		}
		targetOrg, orgErr = s.deps.Store.FindOrganizationBySlug(orgSlug)
		if orgErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("organization not found")
		}
	}

	if targetOrg.Status != domain.OrgStatusActive {
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("organization is disabled")
	}
	if !targetOrg.Settings.EnablePasswordLogin {
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("password login is disabled by organization policy")
	}

	attempt := authAttemptAuditContext{
		Kind:       "password_login",
		Identifier: email,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return PasswordLoginResult{}, domain.Organization{}, err
	}

	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		_ = security.VerifyPassword(password, timingSafeDummyBcryptHash)
		if limitErr := s.failAuthAttempt(attempt, "user_not_found"); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("invalid credentials")
	}
	attempt.User = &user
	if !security.VerifyPassword(password, user.Password) {
		if limitErr := s.failAuthAttempt(attempt, "invalid_password"); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("invalid credentials")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(time.Now().UTC()) {
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("invalid credentials")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		if limitErr := s.failAuthAttempt(attempt, "user_status_"+string(user.Status)); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, loginBlockedByUserStatus(user, "invalid credentials")
	}
	if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID != targetOrg.ID {
		if limitErr := s.failAuthAttempt(attempt, "managed_org_mismatch"); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("account is not a member of this organization")
	}

	member, memberErr := s.deps.Store.GetOrgMember(targetOrg.ID, user.ID)
	if memberErr != nil {
		if limitErr := s.failAuthAttempt(attempt, "not_org_member"); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("account is not a member of this organization")
	}
	if member.Status != domain.OrgMemberActive {
		if limitErr := s.failAuthAttempt(attempt, "org_member_suspended"); limitErr != nil {
			return PasswordLoginResult{}, domain.Organization{}, limitErr
		}
		return PasswordLoginResult{}, domain.Organization{}, fmt.Errorf("organization membership is suspended")
	}

	s.resetAuthAttempt(attempt)
	if authutil.EffectiveUserMFAEnabled(user) {
		challenge, err := s.createMFALoginChallengeWithPrimary(user, targetOrg.ID, "urn:mysso:acr:password", verifyMFACaptcha, clientRisk)
		if err != nil {
			return PasswordLoginResult{}, domain.Organization{}, err
		}
		return PasswordLoginResult{
			RequiresMFA:    true,
			ChallengeToken: challenge.Token,
			MFAMethod:      challenge.Method,
			MaskedTarget:   maskMFATarget(challenge.Method, challenge.Target),
			User:           user,
		}, targetOrg, nil
	}

	result, err := s.continuePostAuthenticationWithRiskOptions(
		user,
		ip,
		"password",
		"urn:mysso:acr:password",
		clientRisk,
		postAuthRiskOptions{
			RiskCaptchaSatisfied: riskOptions.CaptchaSatisfied,
			RiskCaptchaAllowed:   true,
			TargetOrgID:          targetOrg.ID,
			ForceOrgMFA:          targetOrg.Settings.RequireMFA,
		},
		binding...,
	)
	if err != nil {
		return PasswordLoginResult{}, domain.Organization{}, err
	}
	return result, targetOrg, nil
}
