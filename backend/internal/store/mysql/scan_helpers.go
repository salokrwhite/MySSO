package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

const userSelectColumns = `id, country, gender, preferred_locale, email, COALESCE(email_verified, 1), phone, display_name, COALESCE(avatar_url, ''), password_hash, role, COALESCE(account_type, 'personal'), COALESCE(home_org_id, ''), COALESCE(can_create_org, 0), org_creation_application_json, status, freeze_reason, COALESCE(freeze_source, ''), mfa_enabled, mfa_method, COALESCE(mfa_secret, ''), COALESCE(mfa_recovery_codes_json, ''), COALESCE(totp_last_step, 0), COALESCE(announcement_enabled, 0), COALESCE(announcement_content, ''), security_policy_json, auth_version, password_changed_at, last_login_at, created_at, last_device_ip, deletion_requested_at, deletion_scheduled_at`

func scanUser(scanner interface{ Scan(dest ...any) error }) (domain.User, error) {
	var item domain.User
	var orgCreationAppJSON sql.NullString
	var recoveryCodesRaw string
	var securityPolicyJSON sql.NullString
	var passwordChangedAt sql.NullTime
	var lastLoginAt sql.NullTime
	var deletionRequestedAt sql.NullTime
	var deletionScheduledAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.Country, &item.Gender, &item.PreferredLocale, &item.Email, &item.EmailVerified, &item.Phone, &item.DisplayName, &item.AvatarURL, &item.Password, &item.Role, &item.AccountType, &item.HomeOrgID, &item.CanCreateOrg, &orgCreationAppJSON, &item.Status, &item.FreezeReason, &item.FreezeSource, &item.MFAEnabled, &item.MFAMethod, &item.MFASecret, &recoveryCodesRaw, &item.TOTPLastStep, &item.AnnouncementEnabled, &item.AnnouncementContent, &securityPolicyJSON, &item.AuthVersion, &passwordChangedAt, &lastLoginAt, &item.CreatedAt, &item.LastDeviceIP, &deletionRequestedAt, &deletionScheduledAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, ErrNotFound
		}
		return domain.User{}, err
	}
	if strings.TrimSpace(recoveryCodesRaw) != "" {
		var hashes []string
		if err := json.Unmarshal([]byte(recoveryCodesRaw), &hashes); err == nil && len(hashes) > 0 {
			item.MFARecoveryCodeHashes = hashes
			item.MFARecoveryCodesRemaining = len(hashes)
		}
	}
	if item.AccountType == "" {
		item.AccountType = domain.AccountTypePersonal
	}
	if orgCreationAppJSON.Valid && strings.TrimSpace(orgCreationAppJSON.String) != "" {
		var app domain.OrgCreationApplication
		if err := json.Unmarshal([]byte(orgCreationAppJSON.String), &app); err == nil && strings.TrimSpace(app.Status) != "" {
			item.OrgCreationApplication = &app
		}
	}
	if securityPolicyJSON.Valid && strings.TrimSpace(securityPolicyJSON.String) != "" {
		var policy domain.UserSecurityPolicy
		if err := json.Unmarshal([]byte(securityPolicyJSON.String), &policy); err == nil {
			policy.UserID = item.ID
			if policy.LoginStepUpMode == "" {
				policy.LoginStepUpMode = domain.LoginStepUpModeNone
			}
			item.SecurityPolicy = &policy
		}
	}
	if passwordChangedAt.Valid {
		t := passwordChangedAt.Time
		item.PasswordChangedAt = &t
	}
	if lastLoginAt.Valid {
		t := lastLoginAt.Time
		item.LastLoginAt = &t
	}
	if deletionRequestedAt.Valid {
		t := deletionRequestedAt.Time
		item.DeletionRequestedAt = &t
	}
	if deletionScheduledAt.Valid {
		t := deletionScheduledAt.Time
		item.DeletionScheduledAt = &t
	}
	return item, nil
}

func scanUserFromRows(rows *sql.Rows) (domain.User, error) {
	return scanUser(rows)
}

func nullableTime(value *time.Time) any {
	if value == nil || value.IsZero() {
		return nil
	}
	return *value
}

func mustJSON(value any) string {
	payload, _ := json.Marshal(value)
	return string(payload)
}

func parseStringSlice(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err == nil {
		return items
	}
	return strings.Fields(raw)
}

func parseMap(raw string) map[string]any {
	if raw == "" || raw == "null" {
		return nil
	}
	var item map[string]any
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil
	}
	return item
}
