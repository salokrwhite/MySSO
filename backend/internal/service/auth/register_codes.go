package auth

import (
	"fmt"
	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/security"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/templateutil"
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
	if len(password) < 8 {
		return RegisterResult{}, fmt.Errorf("password must be at least 8 characters")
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

	verification, err := s.deps.Store.GetEmailVerificationCode(email, "register", code)
	if err != nil {
		_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(email, "register", 5)
		if limitErr := s.failAuthAttempt(attempt, "invalid_code"); limitErr != nil {
			return RegisterResult{}, limitErr
		}
		return RegisterResult{}, fmt.Errorf("invalid or expired verification code")
	}
	if strings.TrimSpace(verification.Country) != "" && !strings.EqualFold(strings.TrimSpace(verification.Country), country) {
		return RegisterResult{}, fmt.Errorf("registration country does not match verification code")
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(verification.ID); err != nil {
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
	riskMode, err := s.selectPhoneBindingRiskMode(country)
	if err != nil {
		return RegisterResult{}, err
	}
	status := domain.UserActive
	riskRequired := false
	if riskMode == phoneBindingModeImmediate {
		status = domain.UserPending
		riskRequired = true
	}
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
			ID:              uuid.NewString(),
			Country:         country,
			Email:           email,
			Phone:           "",
			DisplayName:     templateutil.DeriveDisplayName(email),
			Password:        passwordHash,
			Role:            input.Role,
			AccountType:     domain.AccountTypePersonal,
			Status:          status,
			PreferredLocale: preferredLocaleForRegistrationCountry(country),
			MFAEnabled:      false,
			MFASecret:       "",
			CreatedAt:       now,
		}
		if err := s.deps.Store.CreateUser(user); err != nil {
			return RegisterResult{}, err
		}
	}
	rollbackUser := func(cause error) error {
		if upgradingManaged {
			return cause
		}
		if deleteErr := s.deps.Store.DeleteUser(user.ID); deleteErr != nil {
			return fmt.Errorf("%w (rollback user failed: %v)", cause, deleteErr)
		}
		return cause
	}
	if riskMode != phoneBindingModeNone || riskRequired {
		if err := s.savePhoneBindingRiskState(user.ID, phoneBindingRiskState{
			Mode:       riskMode,
			Required:   riskRequired,
			LoginCount: 0,
		}); err != nil {
			return RegisterResult{}, rollbackUser(err)
		}
	}
	s.audit.Record(user.ID, user.Role, "user.register", user.ID, map[string]any{
		"upgraded_from_managed": upgradingManaged,
		"previous_home_org_id":  previousHomeOrgID,
		"country": country,
		"ip":      input.IP,
	})
	result := RegisterResult{User: user}
	if riskMode == phoneBindingModeImmediate {
		challenge, challengeErr := s.createPhoneBindingChallenge(user, "post_register", "urn:mysso:acr:phone-binding")
		if challengeErr != nil {
			return RegisterResult{}, rollbackUser(challengeErr)
		}
		result.RequiresPhoneBinding = true
		result.PhoneBindingChallengeToken = challenge.Token
		result.PhoneBindingReason = "post_register"
	}
	s.resetAuthAttempt(attempt)
	return result, nil
}

func (s *AuthService) SendPublicEmailVerificationCode(email, country, purpose string) (int, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	purposeKey := strings.ToLower(strings.TrimSpace(purpose))
	defaultCooldown := s.settings.GetVerificationCodeCooldownSeconds()
	if rem := authutil.DefaultAttemptLimiter.RemainingCooldownSeconds("email", email, purposeKey); rem > 0 {
		return defaultCooldown, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
	}
	cooldownSeconds, err := s.sendEmailVerificationCode(email, country, purpose, true)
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
	cooldownSeconds, err := s.sendSMSVerificationCode(phone, purpose, true)
	if shouldMaskPublicVerificationError(err) {
		authutil.DefaultAttemptLimiter.MarkCooldown("sms", phone, purposeKey, defaultCooldown)
		return defaultCooldown, nil
	}
	return cooldownSeconds, err
}

func (s *AuthService) SendEmailVerificationCode(email, country, purpose string) (int, error) {
	return s.sendEmailVerificationCode(email, country, purpose, true)
}

func (s *AuthService) sendEmailVerificationCode(email, country, purpose string, enforceCooldown bool) (int, error) {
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
	if !s.deps.Mail.Enabled() {
		return 0, fmt.Errorf("smtp not configured")
	}

	cooldownSeconds := s.settings.GetVerificationCodeCooldownSeconds()
	dailyLimit := s.settings.GetVerificationCodeDailyLimit()
	now := time.Now().UTC()
	if dailyLimit.Email > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		count, err := s.deps.Store.CountEmailVerificationCodes(email, startAt, endAt)
		if err != nil {
			return 0, err
		}
		if count >= dailyLimit.Email {
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	}
	if enforceCooldown && cooldownSeconds > 0 {
		if latest, err := s.deps.Store.GetLatestEmailVerificationCode(email, purpose); err == nil {
			nextAvailableAt := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
			if nextAvailableAt.After(now) {
				remaining := int(nextAvailableAt.Sub(now).Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: remaining}
			}
		}
		if ok, rem := authutil.DefaultAttemptLimiter.ReserveCooldown("email", email, purpose, cooldownSeconds); !ok {
			return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
		}
	}
	clearEmailCooldown := func() {
		if enforceCooldown && cooldownSeconds > 0 {
			authutil.DefaultAttemptLimiter.ClearCooldown("email", email, purpose)
		}
	}

	code, err := authutil.GenerateNumericCode(6)
	if err != nil {
		clearEmailCooldown()
		return 0, err
	}
	record := domain.EmailVerificationCode{
		ID:        uuid.NewString(),
		Email:     email,
		Country:   country,
		Purpose:   purpose,
		Code:      code,
		ExpiresAt: now.Add(s.deps.VerificationCodeTTL()),
		Consumed:  false,
		CreatedAt: now,
	}
	_ = s.deps.Store.InvalidateEmailVerificationCodes(email, purpose)
	if dailyLimit.Email > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		saved, err := s.deps.Store.SaveEmailVerificationCodeWithinDailyLimit(record, startAt, endAt, dailyLimit.Email)
		if err != nil {
			clearEmailCooldown()
			return 0, err
		}
		if !saved {
			clearEmailCooldown()
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	} else if err := s.deps.Store.SaveEmailVerificationCode(record); err != nil {
		clearEmailCooldown()
		return 0, err
	}

	subject, body := s.settings.BuildVerificationEmailContent(purpose, email, country, code)
	if err := s.deps.Mail.Send(email, subject, body); err != nil {
		clearEmailCooldown()
		return 0, err
	}
	s.deps.AppendEmailSendLog(email, fmt.Sprintf("主题：%s\n%s", subject, body), s.deps.LookupUserEmailByEmail(email))
	return cooldownSeconds, nil
}

func (s *AuthService) SendSMSVerificationCode(phone, purpose string) (int, error) {
	return s.sendSMSVerificationCode(phone, purpose, true)
}

func (s *AuthService) sendSMSVerificationCode(phone, purpose string, enforceCooldown bool) (int, error) {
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
	if !s.deps.SMS.Enabled() {
		return 0, fmt.Errorf("sms not configured")
	}

	cooldownSeconds := s.settings.GetVerificationCodeCooldownSeconds()
	dailyLimit := s.settings.GetVerificationCodeDailyLimit()
	now := time.Now().UTC()
	if dailyLimit.SMS > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		count, err := s.deps.Store.CountSMSVerificationCodes(phone, startAt, endAt)
		if err != nil {
			return 0, err
		}
		if count >= dailyLimit.SMS {
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	}
	if enforceCooldown && cooldownSeconds > 0 {
		if latest, err := s.deps.Store.GetLatestSMSVerificationCode(phone, purpose); err == nil {
			nextAvailableAt := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
			if nextAvailableAt.After(now) {
				remaining := int(nextAvailableAt.Sub(now).Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: remaining}
			}
		}
		if ok, rem := authutil.DefaultAttemptLimiter.ReserveCooldown("sms", phone, purpose, cooldownSeconds); !ok {
			return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
		}
	}
	clearSMSCooldown := func() {
		if enforceCooldown && cooldownSeconds > 0 {
			authutil.DefaultAttemptLimiter.ClearCooldown("sms", phone, purpose)
		}
	}

	code, err := authutil.GenerateNumericCode(6)
	if err != nil {
		clearSMSCooldown()
		return 0, err
	}
	record := domain.SMSVerificationCode{
		ID:        uuid.NewString(),
		Phone:     phone,
		Purpose:   purpose,
		Code:      code,
		ExpiresAt: now.Add(s.deps.VerificationCodeTTL()),
		Consumed:  false,
		CreatedAt: now,
	}
	_ = s.deps.Store.InvalidateSMSVerificationCodes(phone, purpose)
	if dailyLimit.SMS > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		saved, err := s.deps.Store.SaveSMSVerificationCodeWithinDailyLimit(record, startAt, endAt, dailyLimit.SMS)
		if err != nil {
			clearSMSCooldown()
			return 0, err
		}
		if !saved {
			clearSMSCooldown()
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	} else if err := s.deps.Store.SaveSMSVerificationCode(record); err != nil {
		clearSMSCooldown()
		return 0, err
	}

	content := s.settings.BuildSMSVerificationContent(purpose, phone, code)
	if err := s.deps.SMS.Send(phone, purpose, content, notify.SendOptions{
		Code:    code,
		Minutes: int(s.deps.VerificationCodeTTL().Minutes()),
	}); err != nil {
		clearSMSCooldown()
		return 0, err
	}
	s.deps.AppendPhoneSendLog(phone, content, s.deps.LookupUserEmailByPhone(phone))
	return cooldownSeconds, nil
}
