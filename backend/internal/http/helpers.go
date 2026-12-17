package http

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
)

const (
	defaultListMaxPageSize = 100
	logListMaxPageSize     = 200
)

func parsePageParams(c *gin.Context, defaultSize int) (int, int) {
	return parsePageParamsWithMax(c, defaultSize, defaultListMaxPageSize)
}

func parsePageParamsWithMax(c *gin.Context, defaultSize, maxSize int) (int, int) {
	if defaultSize <= 0 {
		defaultSize = 20
	}
	if maxSize <= 0 {
		maxSize = defaultListMaxPageSize
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultSize)))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = defaultSize
	}
	if pageSize > maxSize {
		pageSize = maxSize
	}
	return page, pageSize
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func toInstallDBConfig(driver, host, port, name, user, password, charset string) config.DBConfig {
	return config.DBConfig{
		Driver:   driver,
		Host:     host,
		Port:     port,
		Name:     name,
		User:     user,
		Password: password,
		Charset:  charset,
	}
}

func buildUserResponse(
	user domain.User,
	avatarURL string,
	personalAnnouncementEnabled bool,
	personalAnnouncementContent string,
) gin.H {
	mfaEnabled := user.MFAEnabled
	mfaMethod := user.MFAMethod
	accountType := user.AccountType
	if accountType == "" {
		accountType = domain.AccountTypePersonal
	}
	return gin.H{
		"id":                            user.ID,
		"country":                       user.Country,
		"gender":                        user.Gender,
		"email":                         user.Email,
		"email_verified":                user.EmailVerified,
		"phone":                         user.Phone,
		"display_name":                  user.DisplayName,
		"role":                          user.Role,
		"account_type":                  accountType,
		"home_org_id":                   user.HomeOrgID,
		"can_create_org":                user.CanCreateOrg,
		"org_creation_application":      user.OrgCreationApplication,
		"status":                        user.Status,
		"mfa_enabled":                   mfaEnabled,
		"mfa_method":                    mfaMethod,
		"mfa_recovery_codes_remaining":  user.MFARecoveryCodesRemaining,
		"last_login_at":                 user.LastLoginAt,
		"last_device_ip":                user.LastDeviceIP,
		"created_at":                    user.CreatedAt,
		"avatar_url":                    avatarURL,
		"deletion_requested_at":         user.DeletionRequestedAt,
		"deletion_scheduled_at":         user.DeletionScheduledAt,
		"preferred_locale":              user.PreferredLocale,
		"personal_announcement_enabled": personalAnnouncementEnabled,
		"personal_announcement_content": personalAnnouncementContent,
	}
}
