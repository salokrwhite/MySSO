package user

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/store"
	"strings"
	"time"
	"unicode"
)

type UserDeletionOrgRef struct {
	OrgID   string `json:"org_id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	IsOwner bool   `json:"is_owner"`
}

type UserDeletionCheckResult struct {
	CanDelete           bool                 `json:"can_delete"`
	OwnedOrganizations  []UserDeletionOrgRef `json:"owned_organizations"`
	JoinedOrganizations []UserDeletionOrgRef `json:"joined_organizations"`
	AuthorizedAppCount  int                  `json:"authorized_app_count"`
	RequirePhoneCode    bool                 `json:"require_phone_code"`
}

func (s *UserService) isLastActiveSuperAdmin(user domain.User) bool {
	holdsSuper := user.Role == domain.RoleAdmin
	if !holdsSuper {
		if superRole, rErr := s.deps.Store.FindRoleByCode(domain.RoleScopePlatform, "", domain.RoleCodePlatformSuperAdmin); rErr == nil {
			bindings, _ := s.deps.Store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, []string{user.ID})
			for _, b := range bindings {
				if b.RoleID == superRole.ID {
					holdsSuper = true
					break
				}
			}
		}
	}
	if !holdsSuper {
		return false
	}
	hasOther, err := s.deps.Store.HasOtherActivePlatformAdmin(user.ID)
	return err != nil || !hasOther
}

func (s *UserService) CheckUserDeletion(userID string) (UserDeletionCheckResult, error) {
	orgs, err := s.deps.Store.ListAllOrganizationsByUser(userID)
	if err != nil {
		return UserDeletionCheckResult{}, err
	}
	owned := make([]UserDeletionOrgRef, 0)
	joined := make([]UserDeletionOrgRef, 0)
	for _, o := range orgs {
		isOwner := o.OwnerUserID == userID
		if !isOwner {
			if ownerRole, rErr := s.deps.Store.FindRoleByCode(domain.RoleScopeOrg, o.ID, domain.RoleCodeOrgOwner); rErr == nil {
				bindings, _ := s.deps.Store.ListRoleBindingsByRole(ownerRole.ID)
				for _, b := range bindings {
					if b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
						isOwner = true
						break
					}
				}
			}
		}
		ref := UserDeletionOrgRef{
			OrgID:   o.ID,
			Name:    o.Name,
			Slug:    o.Slug,
			IsOwner: isOwner,
		}
		if isOwner {
			owned = append(owned, ref)
		} else {
			joined = append(joined, ref)
		}
	}
	consents := s.deps.Store.ListConsentsByUser(userID)
	activeConsents := 0
	for _, c := range consents {
		if c.RevokedAt.IsZero() {
			activeConsents++
		}
	}
	requirePhoneCode := false
	isLastSuper := false
	if user, uErr := s.deps.Store.GetUser(userID); uErr == nil {
		if strings.TrimSpace(user.Phone) != "" {
			if s.settings.IsAccountDeletionPhoneCodeRequired() || (authutil.EffectiveUserMFAEnabled(user) && authutil.EffectiveUserMFAMethod(user) == "sms") {
				requirePhoneCode = true
			}
		}
		isLastSuper = s.isLastActiveSuperAdmin(user)
	}
	return UserDeletionCheckResult{
		CanDelete:           !isLastSuper && len(owned) == 0 && len(joined) == 0,
		OwnedOrganizations:  owned,
		JoinedOrganizations: joined,
		AuthorizedAppCount:  activeConsents,
		RequirePhoneCode:    requirePhoneCode,
	}, nil
}

func (s *UserService) RequestUserDeletion(userID, currentPassword, emailCode, phoneCode, ip, deviceID string) (domain.User, error) {
	check, err := s.CheckUserDeletion(userID)
	if err != nil {
		return domain.User{}, err
	}
	if len(check.OwnedOrganizations) > 0 {
		return domain.User{}, fmt.Errorf("must delete owned organizations before deleting account")
	}
	if len(check.JoinedOrganizations) > 0 {
		return domain.User{}, fmt.Errorf("must leave all joined organizations before deleting account")
	}
	currentPassword = strings.TrimSpace(currentPassword)
	emailCode = strings.TrimSpace(emailCode)
	phoneCode = strings.TrimSpace(phoneCode)
	if currentPassword == "" {
		return domain.User{}, fmt.Errorf("current password is required")
	}
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	if s.isLastActiveSuperAdmin(user) {
		return domain.User{}, fmt.Errorf("cannot delete the last active super administrator")
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return domain.User{}, err
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if email == "" {
		return domain.User{}, fmt.Errorf("email is not bound")
	}
	if emailCode == "" {
		return domain.User{}, fmt.Errorf("email verification code is required")
	}
	emailAttempt := userAttemptAuditContext{
		Kind:       "email_code_verify",
		Identifier: user.ID,
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
		User:       &user,
	}
	if err := s.checkUserAttempt(emailAttempt); err != nil {
		return domain.User{}, err
	}
	emailVerification, err := s.deps.Store.GetEmailVerificationCode(email, "delete_account", emailCode)
	if err != nil {
		_ = s.deps.Store.IncrementEmailVerificationCodeAttempt(email, "delete_account", 5)
		if limitErr := s.failUserAttempt(emailAttempt, "invalid_code"); limitErr != nil {
			return domain.User{}, limitErr
		}
		return domain.User{}, fmt.Errorf("invalid or expired email verification code")
	}
	phone := strings.TrimSpace(user.Phone)
	var phoneVerificationID string
	var smsAttempt userAttemptAuditContext
	hasPhoneVerify := false
	mustVerifyDeletionPhone := phone != "" && (s.settings.IsAccountDeletionPhoneCodeRequired() || (authutil.EffectiveUserMFAEnabled(user) && authutil.EffectiveUserMFAMethod(user) == "sms"))
	if mustVerifyDeletionPhone {
		if phoneCode == "" {
			return domain.User{}, fmt.Errorf("phone verification code is required")
		}
		hasPhoneVerify = true
		smsAttempt = userAttemptAuditContext{
			Kind:       "sms_code_verify",
			Identifier: user.ID,
			IP:         strings.TrimSpace(ip),
			DeviceID:   strings.TrimSpace(deviceID),
			User:       &user,
		}
		if err := s.checkUserAttempt(smsAttempt); err != nil {
			return domain.User{}, err
		}
		phoneVerification, err := s.deps.Store.GetSMSVerificationCode(phone, "delete_account", phoneCode)
		if err != nil {
			_ = s.deps.Store.IncrementSMSVerificationCodeAttempt(phone, "delete_account", 5)
			if limitErr := s.failUserAttempt(smsAttempt, "invalid_code"); limitErr != nil {
				return domain.User{}, limitErr
			}
			return domain.User{}, fmt.Errorf("invalid or expired phone verification code")
		}
		phoneVerificationID = phoneVerification.ID
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "delete_account"); err != nil {
		return domain.User{}, err
	}
	if err := s.deps.Store.ConsumeEmailVerificationCode(emailVerification.ID); err != nil {
		return domain.User{}, err
	}
	s.resetUserAttempt(emailAttempt)
	if hasPhoneVerify {
		if err := s.deps.Store.ConsumeSMSVerificationCode(phoneVerificationID); err != nil {
			return domain.User{}, err
		}
		s.resetUserAttempt(smsAttempt)
	}
	now := time.Now().UTC()
	deletionAt := now.Add(appdefaults.AccountDeletionGracePeriod)
	user.DeletionRequestedAt = &now
	user.DeletionScheduledAt = &deletionAt
	if err := s.InvalidateAuthForSecurityEvent(&user); err != nil {
		return domain.User{}, err
	}
	s.audit.Record(user.ID, user.Role, "user.account.deletion_requested", user.ID, map[string]any{
		"deletion_scheduled_at": deletionAt,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.account.deletion_requested", user.ID, map[string]any{
		"deletion_scheduled_at": deletionAt,
	})
	return user, nil
}

func (s *UserService) CleanupExpiredDeletionRequests() error {
	users, err := s.deps.Store.ListUsersPendingDeletionLimited(time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	var firstErr error
	for _, user := range users {
		if s.isLastActiveSuperAdmin(user) {
			user.DeletionRequestedAt = nil
			user.DeletionScheduledAt = nil
			_ = s.deps.Store.UpdateUser(user)
			continue
		}
		if err := s.deps.Store.DeleteUser(user.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
		runtimekv.Default().PublishUserEvent(user.ID, "auth_invalidated", nil)
	}
	return firstErr
}

func (s *UserService) ExportUserDataCSV(userID, currentPassword, ip, deviceID string) ([]byte, string, error) {
	return s.ExportUserDataCSVWithMFA(userID, currentPassword, "", "urn:mysso:acr:mfa", ip, deviceID)
}

func (s *UserService) ExportUserDataCSVWithMFA(userID, currentPassword, mfaCode, sessionACR, ip, deviceID string) ([]byte, string, error) {
	currentPassword = strings.TrimSpace(currentPassword)
	if currentPassword == "" {
		return nil, "", fmt.Errorf("current password is required")
	}
	if allowed, _ := runtimekv.Default().AllowRateLimit("export_data_user", strings.TrimSpace(userID), 5, time.Hour); !allowed {
		return nil, "", fmt.Errorf("too many data export requests; please try again later")
	}

	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return nil, "", err
	}
	if err := s.VerifyCurrentPassword(user, currentPassword, ip, deviceID); err != nil {
		return nil, "", err
	}
	if authutil.EffectiveUserMFAEnabled(user) {
		if strings.TrimSpace(mfaCode) != "" {
			if err := s.VerifyCurrentMFA(user, mfaCode, ip, deviceID); err != nil {
				return nil, "", err
			}
		} else if !authutil.IsMultiFactorOrPasskeyACR(sessionACR) {
			return nil, "", fmt.Errorf("mfa verification is required to export user data")
		}
	}
	if err := s.enforceSecurityOperationRisk(user, ip, deviceID, "export_user_data"); err != nil {
		return nil, "", err
	}

	consents := s.deps.Store.ListConsentsByUser(userID)
	avatarURL := strings.TrimSpace(user.AvatarURL)
	buffer := &bytes.Buffer{}
	buffer.WriteString("\uFEFF")
	writer := csv.NewWriter(buffer)

	rows := [][]string{
		{"section", "item_key", "item_label", "value", "extra"},
		{"profile", "id", "User ID", user.ID, ""},
		{"profile", "display_name", "Display Name", user.DisplayName, ""},
		{"profile", "gender", "Gender", user.Gender, ""},
		{"profile", "preferred_locale", "Preferred Locale", user.PreferredLocale, ""},
		{"profile", "avatar_url", "Avatar URL", avatarURL, ""},
		{"profile", "email", "Email", user.Email, ""},
		{"profile", "phone", "Phone Number", user.Phone, ""},
		{"profile", "country", "Registration Country", user.Country, ""},
		{"profile", "created_at", "Registered At", user.CreatedAt.Format(time.RFC3339), ""},
	}

	for _, consent := range consents {
		rows = append(rows, []string{
			"consent",
			consent.ID,
			consent.AppName,
			consent.ClientID,
			fmt.Sprintf("authorized_at=%s;scopes=%s", consent.CreatedAt.Format(time.RFC3339), strings.Join(consent.Scopes, "|")),
		})
	}
	sanitizeCSVRows(rows)

	if err := writer.WriteAll(rows); err != nil {
		return nil, "", err
	}
	if err := writer.Error(); err != nil {
		return nil, "", err
	}

	s.audit.Record(user.ID, user.Role, "user.privacy.export_data", user.ID, map[string]any{
		"consent_count": len(consents),
	})
	s.deps.AppendUserOperationLog(user.ID, "user.privacy.export_data", user.ID, map[string]any{
		"consent_count": len(consents),
	})

	fileName := fmt.Sprintf("user-data-%s-%s.csv", user.ID, time.Now().UTC().Format("20060102150405"))
	return buffer.Bytes(), fileName, nil
}

func sanitizeCSVRows(rows [][]string) {
	for rowIndex := range rows {
		for cellIndex := range rows[rowIndex] {
			rows[rowIndex][cellIndex] = sanitizeCSVCell(rows[rowIndex][cellIndex])
		}
	}
}

func sanitizeCSVCell(value string) string {
	trimmed := strings.TrimLeftFunc(value, unicode.IsSpace)
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}
