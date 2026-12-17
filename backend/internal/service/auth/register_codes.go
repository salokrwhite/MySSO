package auth

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/service/common/templateutil"
	"mysso/backend/internal/service/common/verification"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"strings"
	"time"
)

func preferredLocaleForRegistrationCountry(country string) string {
	switch strings.ToUpper(strings.TrimSpace(country)) {
	case "CN":
		return "zh-CN"
	case "HK", "MO", "TW":
		return "zh-TW"
	case "JP":
		return "ja-JP"
	case "KR":
		return "ko-KR"
	case "DE", "AT":
		return "de-DE"
	case "FR":
		return "fr-FR"
	case "ID":
		return "id-ID"
	case "TH":
		return "th-TH"
	case "MX", "AR", "CO", "CL", "PE", "ES":
		return "es-MX"
	case "VN":
		return "vi-VN"
	case "TR":
		return "tr-TR"
	case "BR", "PT":
		return "pt-BR"
	case "SA", "AE", "EG", "QA", "KW", "BH", "OM":
		return "ar-SA"
	case "RU":
		return "ru-RU"
	default:
		return "en-US"
	}
}

func (s *AuthService) canReclaimManagedAccountForPersonalRegister(existingUser domain.User) error {
	if existingUser.Status == domain.UserFrozen && existingUser.FreezeSource == domain.FreezeSourcePlatform {
		return fmt.Errorf("account has been suspended by administrator")
	}
	homeOrgID := strings.TrimSpace(existingUser.HomeOrgID)
	if homeOrgID != "" {
		if _, orgErr := s.deps.Store.GetOrganization(homeOrgID); orgErr == nil {
			if _, memErr := s.deps.Store.GetOrgMember(homeOrgID, existingUser.ID); memErr == nil {
				return fmt.Errorf("email is managed by an enterprise organization")
			}
		}
	}
	if joinedOrgs, orgsErr := s.deps.Store.ListAllOrganizationsByUser(existingUser.ID); orgsErr == nil && len(joinedOrgs) > 0 {
		return fmt.Errorf("email is managed by an enterprise organization")
	}
	return nil
}

func (s *AuthService) Register(input settings.RegisterInput) (RegisterResult, error) {
	if !input.AgreementAccepted || !input.PrivacyAccepted {
		return RegisterResult{}, fmt.Errorf("agreement and privacy policy must be accepted")
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	country := strings.ToUpper(strings.TrimSpace(input.Country))
	code := strings.TrimSpace(input.Code)
	password := input.Password

	if !s.settings.IsUserRegistrationAllowed() {
		return RegisterResult{}, fmt.Errorf("current system does not allow registration")
	}
	if _, restricted := orgdomain.IsEmailDomainRestrictedForPlatformRegister(s.deps.Store, email); restricted {
		return RegisterResult{}, fmt.Errorf("email domain is restricted by organization policy")
	}
	if email == "" || country == "" || code == "" || password == "" {
		return RegisterResult{}, fmt.Errorf("country, email, password and verification code are required")
	}
	validatedCountry, countryErr := s.settings.ValidateRegistrationCountry(country)
	if countryErr != nil {
		return RegisterResult{}, countryErr
	}
	country = validatedCountry
	pwdPolicy := s.settings.GetPasswordPolicy()
	if err := passwordpolicy.ValidatePassword(password, email, pwdPolicy); err != nil {
		return RegisterResult{}, err
	}
	if input.Role != domain.RoleUser {
		return RegisterResult{}, fmt.Errorf("unsupported self-registration role")
	}
	attempt := authAttemptAuditContext{
		Kind:       "register_code_verify",
		Identifier: email,
		IP:         strings.TrimSpace(input.IP),
		DeviceID:   strings.TrimSpace(input.DeviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return RegisterResult{}, err
	}
	existingUser, existingErr := s.deps.Store.FindUserByEmail(email)
	upgradingManaged := false
	previousHomeOrgID := ""
	if existingErr == nil {
		if existingUser.AccountType != domain.AccountTypeManaged {
			if limitErr := s.failAuthAttempt(attempt, "user_exists"); limitErr != nil {
				return RegisterResult{}, limitErr
			}
			return RegisterResult{}, fmt.Errorf("user already exists")
		}
		if reclaimErr := s.canReclaimManagedAccountForPersonalRegister(existingUser); reclaimErr != nil {
			reason := "managed_org_bound"
			if existingUser.Status == domain.UserFrozen && existingUser.FreezeSource == domain.FreezeSourcePlatform {
				reason = "user_platform_frozen"
			}
			if limitErr := s.failAuthAttempt(attempt, reason); limitErr != nil {
				return RegisterResult{}, limitErr
			}
			return RegisterResult{}, reclaimErr
		}
		upgradingManaged = true
		previousHomeOrgID = existingUser.HomeOrgID
	}

	codeRecord, err := verification.LookupEmail(s.deps.Store, email, "register", code, "invalid or expired verification code", func() error {
		return s.failAuthAttempt(attempt, "invalid_code")
	})
	if err != nil {
		return RegisterResult{}, err
	}
	if strings.TrimSpace(codeRecord.Country) != "" && !strings.EqualFold(strings.TrimSpace(codeRecord.Country), country) {
		return RegisterResult{}, fmt.Errorf("registration country does not match verification code")
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(codeRecord.ID); err != nil {
		return RegisterResult{}, err
	}
	if s.risk != nil {
		registrationRisk, riskErr := s.risk.AssessLogin(riskservice.LoginParams{
			UserID: "",
			IP:     strings.TrimSpace(input.IP),
			Client: riskservice.ClientInfo{
				Fingerprint: strings.TrimSpace(input.DeviceID),
				ClientType:  "web",
				Signals:     []string{"register"},
			},
		})
		if riskErr != nil {
			return RegisterResult{}, riskErr
		}
		if registrationRisk.Action != riskservice.ActionAllow {
			s.risk.RecordLogin("", input.IP, "", riskservice.ClientInfo{ClientType: "web", Fingerprint: strings.TrimSpace(input.DeviceID), Signals: []string{"register"}}, registrationRisk, false)
			return RegisterResult{}, fmt.Errorf("access_denied")
		}
	}
	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return RegisterResult{}, err
	}

	now := time.Now().UTC()
	status := domain.UserActive
	if _, restricted := orgdomain.IsEmailDomainRestrictedForPlatformRegister(s.deps.Store, email); restricted {
		return RegisterResult{}, fmt.Errorf("email domain is restricted by organization policy")
	}
	var user domain.User
	if upgradingManaged {
		if reclaimErr := s.canReclaimManagedAccountForPersonalRegister(existingUser); reclaimErr != nil {
			return RegisterResult{}, reclaimErr
		}
		user = existingUser
		user.Country = country
		user.EmailVerified = true
		user.EmailUnverified = false
		user.Phone = ""
		user.Password = passwordHash
		user.PasswordChangedAt = &now
		user.AccountType = domain.AccountTypePersonal
		user.HomeOrgID = ""
		user.Status = status
		user.FreezeReason = ""
		user.FreezeSource = ""
		user.MFAEnabled = false
		user.MFAMethod = ""
		user.MFASecret = ""
		user.MFARecoveryCodeHashes = nil
		user.MFARecoveryCodesRemaining = 0
		user.TOTPLastStep = 0
		user.DeletionRequestedAt = nil
		user.DeletionScheduledAt = nil
		if strings.TrimSpace(user.DisplayName) == "" {
			user.DisplayName = templateutil.DeriveDisplayName(email)
		}
		if strings.TrimSpace(user.PreferredLocale) == "" {
			user.PreferredLocale = preferredLocaleForRegistrationCountry(country)
		}
		user.AuthVersion++
		if err := s.deps.Store.UpdateUserAndInvalidateAuth(user); err != nil {
			return RegisterResult{}, err
		}
		if passkeys, pErr := s.deps.Store.ListPasskeysByUser(user.ID); pErr == nil && len(passkeys) > 0 {
			pkIDs := make([]string, 0, len(passkeys))
			for _, pk := range passkeys {
				pkIDs = append(pkIDs, pk.ID)
			}
			_ = s.deps.Store.DeletePasskeys(pkIDs)
		}
		_ = s.deps.Store.ClearUserRiskProfile(user.ID)
		oldAvatar := strings.TrimSpace(existingUser.AvatarURL)
		_ = s.deps.Store.UpdateUserAvatar(user.ID, "")
		if oldAvatar != "" {
			scopedAvatarPrefix := "user-avatar-" + appurl.UploadOwnerScopeToken(user.ID) + "__"
			appurl.RemoveReplacedUploadedFileWithPrefix(oldAvatar, "", scopedAvatarPrefix)
		}
		_ = s.deps.Store.DeleteConsentsByUser(user.ID)
		_ = s.deps.Store.DeleteUserSecurityPolicy(user.ID)
		if previousHomeOrgID != "" {
			_ = s.deps.Store.DeleteOrgMember(previousHomeOrgID, user.ID)
			_ = s.deps.Store.ReplaceRoleBindingsBySubject(domain.RoleScopeOrg, previousHomeOrgID, domain.RoleSubjectUser, user.ID, nil)
			_ = s.deps.Store.ClearSessionsActiveOrgByUser(user.ID, previousHomeOrgID)
			_ = s.deps.Store.RevokeRefreshTokensByUserAndOrg(user.ID, previousHomeOrgID)
			for _, app := range s.deps.Store.ListAppsByOrg(previousHomeOrgID) {
				_, _ = s.deps.Store.BumpAppUserAccessVersion(app.ID, user.ID, now)
				_ = s.deps.Store.RevokeRefreshTokensByUserClient(user.ID, app.ClientID)
			}
			runtimekv.Default().PublishInvalidation("rbac_org", previousHomeOrgID)
		}
		runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
		runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	} else {
		user = domain.User{
			ID:                uuid.NewString(),
			Country:           country,
			Email:             email,
			Phone:             "",
			DisplayName:       templateutil.DeriveDisplayName(email),
			Password:          passwordHash,
			PasswordChangedAt: &now,
			Role:              input.Role,
			AccountType:       domain.AccountTypePersonal,
			Status:            status,
			PreferredLocale:   preferredLocaleForRegistrationCountry(country),
			MFAEnabled:        false,
			MFASecret:         "",
			CreatedAt:         now,
		}
		if err := s.deps.Store.CreateUser(user); err != nil {
			return RegisterResult{}, err
		}
	}
	passwordpolicy.RecordPasswordHistory(s.deps.Store, user.ID, passwordHash, pwdPolicy.HistoryCount)
	s.audit.Record(user.ID, user.Role, "user.register", user.ID, map[string]any{
		"upgraded_from_managed": upgradingManaged,
		"previous_home_org_id":  previousHomeOrgID,
		"country":               country,
		"ip":                    input.IP,
	})
	s.resetAuthAttempt(attempt)
	return RegisterResult{User: user}, nil
}

func (s *AuthService) SendPublicEmailVerificationCode(email, country, purpose string) (int, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	purposeKey := strings.ToLower(strings.TrimSpace(purpose))
	defaultCooldown := s.settings.GetVerificationCodeCooldownSeconds()
	if rem := authutil.DefaultAttemptLimiter.RemainingCooldownSeconds("email", email, purposeKey); rem > 0 {
		return defaultCooldown, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
	}
	cooldownSeconds, err := s.sendEmailVerificationCode(email, country, purpose)
	if shouldMaskPublicVerificationError(err) {
		authutil.DefaultAttemptLimiter.MarkCooldown("email", email, purposeKey, defaultCooldown)
		return defaultCooldown, nil
	}
	return cooldownSeconds, err
}

func (s *AuthService) SendPublicSMSVerificationCode(phone, purpose string) (int, error) {
	phone = strings.TrimSpace(phone)
	purposeKey := strings.ToLower(strings.TrimSpace(purpose))
	if strings.EqualFold(purposeKey, "login") && !s.settings.IsPhoneVerificationEnabled() {
		return 0, fmt.Errorf("phone verification is disabled")
	}
	defaultCooldown := s.settings.GetVerificationCodeCooldownSeconds()
	if rem := authutil.DefaultAttemptLimiter.RemainingCooldownSeconds("sms", phone, purposeKey); rem > 0 {
		return defaultCooldown, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
	}
	cooldownSeconds, err := s.sendSMSVerificationCode(phone, purpose)
	if shouldMaskPublicVerificationError(err) {
		authutil.DefaultAttemptLimiter.MarkCooldown("sms", phone, purposeKey, defaultCooldown)
		return defaultCooldown, nil
	}
	return cooldownSeconds, err
}

func (s *AuthService) SendEmailVerificationCode(email, country, purpose string) (int, error) {
	return s.sendEmailVerificationCode(email, country, purpose)
}

func (s *AuthService) sendEmailVerificationCode(email, country, purpose string) (int, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	country = strings.ToUpper(strings.TrimSpace(country))
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if email == "" {
		return 0, fmt.Errorf("email is required")
	}
	if purpose != "register" && purpose != "login" && purpose != "mfa_login" && purpose != "login_step_up" && purpose != "login_mfa_enrollment" && purpose != "change_email" && purpose != "reset_password" && purpose != "delete_account" && purpose != "verify_email" {
		return 0, fmt.Errorf("unsupported verification purpose")
	}
	if purpose == "register" {
		if !s.settings.IsUserRegistrationAllowed() {
			return 0, fmt.Errorf("current system does not allow registration")
		}
		if country == "" {
			return 0, fmt.Errorf("country is required")
		}
		validatedCountry, countryErr := s.settings.ValidateRegistrationCountry(country)
		if countryErr != nil {
			return 0, countryErr
		}
		country = validatedCountry
		if _, restricted := orgdomain.IsEmailDomainRestrictedForPlatformRegister(s.deps.Store, email); restricted {
			return 0, fmt.Errorf("email domain is restricted by organization policy")
		}
		if existing, err := s.deps.Store.FindUserByEmail(email); err == nil {
			if existing.AccountType != domain.AccountTypeManaged {
				return 0, fmt.Errorf("user already exists")
			}
			if reclaimErr := s.canReclaimManagedAccountForPersonalRegister(existing); reclaimErr != nil {
				return 0, reclaimErr
			}
		}
	}
	if purpose == "login" {
		if existing, err := s.deps.Store.FindUserByEmail(email); err == nil && existing.AccountType == domain.AccountTypeManaged {
			return 0, fmt.Errorf("managed account must sign in via organization login")
		}
	}
	if purpose == "change_email" {
		if _, err := s.deps.Store.FindUserByEmail(email); err == nil {
			return 0, fmt.Errorf("user already exists")
		}
	}
	if purpose != "register" {
		if user, err := s.deps.Store.FindUserByEmail(email); err == nil {
			country = strings.ToUpper(strings.TrimSpace(user.Country))
		}
	}
	if purpose == "mfa_login" || purpose == "login_step_up" || purpose == "login_mfa_enrollment" {
		if _, err := s.deps.Store.FindUserByEmail(email); err != nil {
			return 0, fmt.Errorf("user not found")
		}
	}
	if purpose == "reset_password" {
		user, err := s.deps.Store.FindUserByEmail(email)
		if err != nil {
			return 0, fmt.Errorf("user not found")
		}
		if user.AccountType == domain.AccountTypeManaged {
			return 0, fmt.Errorf("managed account password must be reset by organization administrator")
		}
	}
	if purpose == "delete_account" || purpose == "verify_email" {
		if _, err := s.deps.Store.FindUserByEmail(email); err != nil {
			return 0, fmt.Errorf("user not found")
		}
	}
	return verification.SendEmailCode(s.deps, s.settings, email, country, purpose, "")
}

func (s *AuthService) SendSMSVerificationCode(phone, purpose string) (int, error) {
	return s.sendSMSVerificationCode(phone, purpose)
}

func (s *AuthService) sendSMSVerificationCode(phone, purpose string) (int, error) {
	if s.settings != nil && !s.settings.IsPhoneVerificationEnabled() {
		return 0, fmt.Errorf("phone verification is disabled")
	}
	phone = strings.TrimSpace(phone)
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if phone == "" {
		return 0, fmt.Errorf("phone is required")
	}
	if purpose != "change_phone" && purpose != "login" && purpose != "mfa_login" && purpose != "login_step_up" && purpose != "login_mfa_enrollment" && purpose != "risk_phone_binding" && purpose != "delete_account" {
		return 0, fmt.Errorf("unsupported sms verification purpose")
	}
	if purpose == "change_phone" {
		if _, err := s.deps.Store.FindUserByPhone(phone); err == nil {
			return 0, fmt.Errorf("phone already bound")
		}
	}
	if purpose == "risk_phone_binding" {
		if _, err := s.deps.Store.FindUserByPhone(phone); err == nil {
			return 0, fmt.Errorf("phone already bound")
		}
	}
	if purpose == "login" {
		user, err := s.deps.Store.FindUserByPhone(phone)
		if err != nil || user.AccountType == domain.AccountTypeManaged {
			return 0, fmt.Errorf("user not found")
		}
	}
	if purpose == "mfa_login" || purpose == "login_step_up" || purpose == "login_mfa_enrollment" || purpose == "delete_account" {
		if _, err := s.deps.Store.FindUserByPhone(phone); err != nil {
			return 0, fmt.Errorf("user not found")
		}
	}
	return verification.SendSMSCode(s.deps, s.settings, phone, purpose, "")
}
