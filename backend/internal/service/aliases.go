package service

import (
	"mysso/backend/internal/service/admin"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/templateutil"
	"mysso/backend/internal/service/oauth"
	"mysso/backend/internal/service/settings"
)

type PasswordLoginResult = auth.PasswordLoginResult
type PasswordLoginRiskOptions = auth.PasswordLoginRiskOptions
type SendMagicLinkInput = auth.SendMagicLinkInput
type SendMagicLinkResult = auth.SendMagicLinkResult
type MagicLinkInspectResult = auth.MagicLinkInspectResult
type MagicLinkPollResult = auth.MagicLinkPollResult
type AuthTOTPSetupPayload = auth.TOTPSetupPayload
type RegisterInput = settings.RegisterInput
type VerificationCooldownError = settings.VerificationCooldownError
type DeviceBindingInput = settings.DeviceBindingInput
type SystemSettings = settings.SystemSettings
type TestRedisInput = settings.TestRedisInput
type LogoutResult = oauth.LogoutResult
type CreateUserInput = admin.CreateUserInput
type UpdateUserInput = admin.UpdateUserInput
type UpdateUserSecurityPolicyInput = admin.UpdateUserSecurityPolicyInput

var ErrForbidden = appurl.ErrForbidden
var ErrInvalidClientCredentials = appurl.ErrInvalidClientCredentials
var ErrCaptchaRequired = auth.ErrCaptchaRequired

func BuildAuthorizeRedirect(baseRedirect, code, state string) string {
	return appurl.BuildAuthorizeRedirect(baseRedirect, code, state)
}

func BuildAuthorizeErrorRedirect(baseRedirect, errorCode, description, state string) string {
	return appurl.BuildAuthorizeErrorRedirect(baseRedirect, errorCode, description, state)
}

func SplitListSetting(raw string) []string {
	return templateutil.SplitListSetting(raw)
}

func NormalizePublicHTTPURL(raw string) string {
	return settings.NormalizePublicHTTPURL(raw)
}
