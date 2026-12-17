package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/service/common/templateutil"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
)

const maxMagicLinkOIDCQueryLength = 4096

var allowedMagicLinkOIDCQueryKeys = map[string]struct{}{
	"client_id":             {},
	"redirect_uri":          {},
	"response_type":         {},
	"scope":                 {},
	"state":                 {},
	"nonce":                 {},
	"code_challenge":        {},
	"code_challenge_method": {},
	"prompt":                {},
	"login_hint":            {},
	"max_age":               {},
	"acr_values":            {},
	"ui_locales":            {},
	"locale":                {},
}

type SendMagicLinkInput struct {
	Email     string
	Locale    string
	OIDCQuery string
	OrgMode   string
	OrgSlug   string
	IP        string
	DeviceID  string
	UserAgent string
}

type SendMagicLinkResult struct {
	CooldownSeconds int
	PollToken       string
	VerifyCode      string
	ExpiresAt       time.Time
}

type MagicLinkInspectResult struct {
	Status        string    `json:"status"`
	Email         string    `json:"email,omitempty"`
	RequestIP     string    `json:"request_ip,omitempty"`
	RequestDevice string    `json:"request_device,omitempty"`
	VerifyCode    string    `json:"verify_code,omitempty"`
	OrgName       string    `json:"org_name,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitempty"`
}

type MagicLinkPollResult struct {
	Status string
	Login  *PasswordLoginResult
}

func sanitizeMagicLinkOIDCQuery(raw string) string {
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "?"))
	if trimmed == "" || len(trimmed) > maxMagicLinkOIDCQueryLength {
		return ""
	}
	parsed, err := url.ParseQuery(trimmed)
	if err != nil {
		return ""
	}
	clean := url.Values{}
	for key, vals := range parsed {
		if _, allowed := allowedMagicLinkOIDCQueryKeys[key]; !allowed || len(vals) == 0 {
			continue
		}
		v := strings.TrimSpace(vals[0])
		if v == "" || strings.ContainsAny(v, "\r\n\x00") {
			continue
		}
		clean.Set(key, v)
	}
	return clean.Encode()
}

func summarizeMagicLinkUserAgent(ua string) string {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return "Unknown Browser"
	}
	browser := "Browser"
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "chrome/") || strings.Contains(lower, "crios/"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox/") || strings.Contains(lower, "fxios/"):
		browser = "Firefox"
	case strings.Contains(lower, "safari/"):
		browser = "Safari"
	}
	osName := "Unknown OS"
	switch {
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ios"):
		osName = "iOS"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	}
	return browser + " / " + osName
}

func generateMagicLinkVerifyCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(10000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%07d", n.Int64()), nil
}

func (s *AuthService) signMagicLinkPollToken(expiresAt time.Time, deviceID string) (string, string, error) {
	rawNonce := make([]byte, 32)
	if _, err := rand.Read(rawNonce); err != nil {
		return "", "", err
	}
	noncePart := base64.RawURLEncoding.EncodeToString(rawNonce)
	expPart := strconv.FormatInt(expiresAt.UTC().Unix(), 10)
	payload := noncePart + "." + expPart
	mac := hmac.New(sha256.New, s.deps.MagicLinkPollSigningKey())
	_, _ = mac.Write([]byte(payload + "." + strings.TrimSpace(deviceID)))
	sigPart := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	token := payload + "." + sigPart
	return token, crypto.HashMagicLinkToken(token), nil
}

func (s *AuthService) verifyMagicLinkPollToken(pollToken, deviceID string) (time.Time, bool) {
	pollToken = strings.TrimSpace(pollToken)
	if pollToken == "" || len(pollToken) > 512 {
		return time.Time{}, false
	}
	parts := strings.Split(pollToken, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return time.Time{}, false
	}
	expUnix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || expUnix <= 0 {
		return time.Time{}, false
	}
	payload := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, s.deps.MagicLinkPollSigningKey())
	_, _ = mac.Write([]byte(payload + "." + strings.TrimSpace(deviceID)))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expectedSig)) != 1 {
		return time.Time{}, false
	}
	return time.Unix(expUnix, 0).UTC(), true
}

func (s *AuthService) resolveFrontendBaseURL() string {
	base := ""
	if s.settings != nil {
		if sys, err := s.settings.GetSystemSettingsReadOnly(); err == nil && sys != nil {
			base = strings.TrimSpace(sys.FrontendBaseURL)
		}
	}
	if base == "" && s.deps != nil && s.deps.Cfg != nil {
		base = strings.TrimSpace(s.deps.Cfg.HTTP.FrontendBase)
	}
	if base == "" {
		base = appdefaults.DefaultFrontendBaseURL
	}
	return strings.TrimRight(base, "/")
}

func (s *AuthService) buildMagicLinkFrontendURL(rawToken, locale string) string {
	base := s.resolveFrontendBaseURL()
	q := url.Values{}
	q.Set("magic_token", rawToken)
	if trimmedLocale := strings.TrimSpace(locale); trimmedLocale != "" {
		q.Set("locale", trimmedLocale)
	}
	return base + "/login/magic?" + q.Encode()
}

func isPlausibleEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at >= len(email)-1 {
		return false
	}
	if strings.ContainsAny(email, " \t\r\n\x00") {
		return false
	}
	return strings.Contains(email[at+1:], ".")
}

func (s *AuthService) magicLinkContextRequiresStrictMFA(user domain.User, oidcQuery string) bool {
	if strings.TrimSpace(oidcQuery) != "" {
		if parsed, err := url.ParseQuery(oidcQuery); err == nil {
			if acrVals := strings.ToLower(strings.TrimSpace(parsed.Get("acr_values"))); strings.Contains(acrVals, "+mfa") {
				return true
			}
			if clientID := strings.TrimSpace(parsed.Get("client_id")); clientID != "" {
				if app, appErr := s.deps.Store.FindAppByClientID(clientID); appErr == nil && strings.TrimSpace(app.OrgID) != "" {
					appOrgID := strings.TrimSpace(app.OrgID)
					if org, orgErr := s.deps.Store.GetOrganization(appOrgID); orgErr == nil && org.Status == domain.OrgStatusActive && org.Settings.RequireMFA {
						if member, mErr := s.deps.Store.GetOrgMember(appOrgID, user.ID); mErr == nil && member.Status == domain.OrgMemberActive {
							return true
						}
					}
				}
			}
		}
	}
	if orgs, err := s.deps.Store.ListAllOrganizationsByUser(user.ID); err == nil {
		for _, org := range orgs {
			if org.Status == domain.OrgStatusActive && org.Settings.RequireMFA {
				if member, mErr := s.deps.Store.GetOrgMember(org.ID, user.ID); mErr == nil && member.Status == domain.OrgMemberActive {
					return true
				}
			}
		}
	}
	return false
}

func (s *AuthService) SendMagicLink(input SendMagicLinkInput) (SendMagicLinkResult, error) {
	if s.settings != nil && !s.settings.IsMagicLinkLoginEnabled() {
		return SendMagicLinkResult{}, fmt.Errorf("magic link login is disabled")
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !isPlausibleEmail(email) {
		return SendMagicLinkResult{}, fmt.Errorf("valid email is required")
	}
	if !s.deps.Mail.Enabled() {
		return SendMagicLinkResult{}, fmt.Errorf("smtp not configured")
	}

	var targetOrg *domain.Organization
	orgMode := strings.ToLower(strings.TrimSpace(input.OrgMode))
	orgSlug := strings.ToLower(strings.TrimSpace(input.OrgSlug))
	if orgMode != "" || orgSlug != "" {
		var resolvedOrg domain.Organization
		switch orgMode {
		case "email_domain":
			var found bool
			resolvedOrg, found = orgdomain.FindActiveOrgByEmailDomain(s.deps.Store, email)
			if !found {
				return SendMagicLinkResult{}, fmt.Errorf("organization not found for email domain")
			}
		default:
			if orgSlug == "" {
				return SendMagicLinkResult{}, fmt.Errorf("organization slug is required")
			}
			var orgErr error
			resolvedOrg, orgErr = s.deps.Store.FindOrganizationBySlug(orgSlug)
			if orgErr != nil {
				return SendMagicLinkResult{}, fmt.Errorf("organization not found")
			}
		}
		if resolvedOrg.Status != domain.OrgStatusActive {
			return SendMagicLinkResult{}, fmt.Errorf("organization is disabled")
		}
		if !resolvedOrg.Settings.EnableMagicLinkLogin {
			return SendMagicLinkResult{}, fmt.Errorf("magic link login is disabled by organization policy")
		}
		targetOrg = &resolvedOrg
	}

	cooldownSeconds := appdefaults.DefaultVerificationCodeCooldownSeconds
	var dailyLimit settings.VerificationCodeDailyLimit
	ttl := time.Duration(appdefaults.DefaultMagicLinkTTLMinutes) * time.Minute
	if s.settings != nil {
		cooldownSeconds = s.settings.GetVerificationCodeCooldownSeconds()
		dailyLimit = s.settings.GetVerificationCodeDailyLimit()
		ttl = s.settings.GetMagicLinkTTL()
	}

	now := time.Now().UTC()
	if cooldownSeconds > 0 {
		if latest, err := s.deps.Store.GetLatestMagicLinkChallenge(email); err == nil {
			nextAvailableAt := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
			if nextAvailableAt.After(now) {
				remaining := int(nextAvailableAt.Sub(now).Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return SendMagicLinkResult{CooldownSeconds: cooldownSeconds}, &settings.VerificationCooldownError{RetryAfterSeconds: remaining}
			}
		}
		if ok, rem := authutil.DefaultAttemptLimiter.ReserveCooldown("email", email, "magic_link", cooldownSeconds); !ok {
			return SendMagicLinkResult{CooldownSeconds: cooldownSeconds}, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
		}
	}
	clearCooldown := func() {
		if cooldownSeconds > 0 {
			authutil.DefaultAttemptLimiter.ClearCooldown("email", email, "magic_link")
		}
	}

	expiresAt := now.Add(ttl)
	pollToken, pollTokenHash, err := s.signMagicLinkPollToken(expiresAt, input.DeviceID)
	if err != nil {
		clearCooldown()
		return SendMagicLinkResult{}, err
	}
	verifyCode, err := generateMagicLinkVerifyCode()
	if err != nil {
		clearCooldown()
		return SendMagicLinkResult{}, err
	}
	// Anti-enumeration response returned identically whether or not the account is eligible.
	antiEnumResult := SendMagicLinkResult{
		CooldownSeconds: cooldownSeconds,
		PollToken:       pollToken,
		VerifyCode:      verifyCode,
		ExpiresAt:       expiresAt,
	}

	user, err := s.deps.Store.FindUserByEmail(email)
	if err != nil {
		return antiEnumResult, nil
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return antiEnumResult, nil
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(now) {
		return antiEnumResult, nil
	}
	targetOrgID := ""
	if targetOrg == nil {
		if user.AccountType == domain.AccountTypeManaged {
			return antiEnumResult, nil
		}
	} else {
		targetOrgID = targetOrg.ID
		if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID != targetOrg.ID {
			return antiEnumResult, nil
		}
		member, memberErr := s.deps.Store.GetOrgMember(targetOrg.ID, user.ID)
		if memberErr != nil || member.Status != domain.OrgMemberActive {
			return antiEnumResult, nil
		}
	}

	rawToken, tokenHash, err := crypto.GenerateMagicLinkToken()
	if err != nil {
		clearCooldown()
		return SendMagicLinkResult{}, err
	}
	sanitizedQuery := sanitizeMagicLinkOIDCQuery(input.OIDCQuery)
	challenge := domain.MagicLinkChallenge{
		ID:              uuid.NewString(),
		TokenHash:       tokenHash,
		PollTokenHash:   pollTokenHash,
		UserID:          user.ID,
		Email:           email,
		TargetOrgID:     targetOrgID,
		OIDCQuery:       sanitizedQuery,
		RequestIP:       strings.TrimSpace(input.IP),
		RequestDeviceID: strings.TrimSpace(input.DeviceID),
		RequestUA:       summarizeMagicLinkUserAgent(input.UserAgent),
		VerifyCode:      verifyCode,
		Status:          domain.MagicLinkStatusPending,
		ExpiresAt:       expiresAt,
		CreatedAt:       now,
	}

	startAt, endAt := settings.ChinaDayRange(now)
	saved, err := s.deps.Store.SaveMagicLinkChallengeWithinDailyLimit(challenge, startAt, endAt, dailyLimit.Email)
	if err != nil {
		clearCooldown()
		return SendMagicLinkResult{}, err
	}
	if !saved {
		return antiEnumResult, nil
	}

	locale := strings.TrimSpace(input.Locale)
	if locale == "" {
		locale = strings.TrimSpace(user.PreferredLocale)
	}
	magicLinkURL := s.buildMagicLinkFrontendURL(rawToken, locale)
	ttlMinutes := int(ttl.Minutes())
	if ttlMinutes < 1 {
		ttlMinutes = 1
	}
	var subject, body string
	if s.settings != nil {
		subject, body = s.settings.BuildMagicLinkEmailContent(
			user.Email,
			user.Country,
			locale,
			magicLinkURL,
			challenge.RequestIP,
			challenge.RequestUA,
			challenge.VerifyCode,
			ttlMinutes,
		)
	} else {
		replacements := map[string]string{
			"{{magic_link}}":  magicLinkURL,
			"{{minutes}}":     strconv.Itoa(ttlMinutes),
			"{{email}}":       user.Email,
			"{{site_name}}":   appdefaults.DefaultSiteName,
			"{{ip}}":          strings.TrimSpace(challenge.RequestIP),
			"{{device}}":      strings.TrimSpace(challenge.RequestUA),
			"{{verify_code}}": strings.TrimSpace(challenge.VerifyCode),
		}
		subject = templateutil.RenderTemplate(appdefaults.DefaultMagicLinkSubjectTemplate, replacements)
		body = templateutil.RenderTemplate(appdefaults.DefaultMagicLinkBodyTemplate, replacements)
	}

	if err := s.deps.Mail.Send(user.Email, subject, body); err != nil {
		clearCooldown()
		return SendMagicLinkResult{}, err
	}
	s.deps.AppendEmailSendLog(user.Email, fmt.Sprintf("主题：%s\n%s", subject, body), user.Email)
	s.audit.Record(user.ID, user.Role, "auth.magic_link.send", user.ID, map[string]any{
		"email":         user.Email,
		"target_org_id": targetOrgID,
		"ip":            strings.TrimSpace(input.IP),
	})
	return antiEnumResult, nil
}

func (s *AuthService) validateMagicLinkEligibility(challenge domain.MagicLinkChallenge, now time.Time) (domain.User, *domain.Organization, error) {
	user, err := s.deps.Store.GetUser(challenge.UserID)
	if err != nil {
		return domain.User{}, nil, fmt.Errorf("magic link is invalid or expired")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(now) {
		return domain.User{}, nil, fmt.Errorf("magic link is invalid or expired")
	}
	if user.Status != domain.UserActive && user.Status != domain.UserPending {
		return domain.User{}, nil, loginBlockedByUserStatus(user, "magic link is invalid or expired")
	}

	var targetOrg *domain.Organization
	targetOrgID := strings.TrimSpace(challenge.TargetOrgID)
	if targetOrgID == "" {
		if user.AccountType == domain.AccountTypeManaged {
			return domain.User{}, nil, fmt.Errorf("managed account must sign in via organization login")
		}
	} else {
		orgItem, orgErr := s.deps.Store.GetOrganization(targetOrgID)
		if orgErr != nil || orgItem.Status != domain.OrgStatusActive {
			return domain.User{}, nil, fmt.Errorf("organization is disabled")
		}
		if !orgItem.Settings.EnableMagicLinkLogin {
			return domain.User{}, nil, fmt.Errorf("magic link login is disabled by organization policy")
		}
		if user.AccountType == domain.AccountTypeManaged && user.HomeOrgID != orgItem.ID {
			return domain.User{}, nil, fmt.Errorf("account is not a member of this organization")
		}
		member, memberErr := s.deps.Store.GetOrgMember(orgItem.ID, user.ID)
		if memberErr != nil || member.Status != domain.OrgMemberActive {
			return domain.User{}, nil, fmt.Errorf("account is not a member of this organization")
		}
		targetOrg = &orgItem
	}
	return user, targetOrg, nil
}

func (s *AuthService) InspectMagicLink(rawToken, ip, deviceID string) (MagicLinkInspectResult, error) {
	if s.settings != nil && !s.settings.IsMagicLinkLoginEnabled() {
		return MagicLinkInspectResult{}, fmt.Errorf("magic link login is disabled")
	}
	attempt := authAttemptAuditContext{
		Kind:       "magic_link_verify",
		Identifier: "",
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return MagicLinkInspectResult{}, err
	}
	tokenHash := crypto.HashMagicLinkToken(rawToken)
	if tokenHash == "" {
		if limitErr := s.failAuthAttempt(attempt, "empty_token"); limitErr != nil {
			return MagicLinkInspectResult{}, limitErr
		}
		return MagicLinkInspectResult{}, fmt.Errorf("magic link is invalid or expired")
	}
	challenge, err := s.deps.Store.GetMagicLinkChallengeByTokenHash(tokenHash)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "invalid_token"); limitErr != nil {
			return MagicLinkInspectResult{}, limitErr
		}
		return MagicLinkInspectResult{}, fmt.Errorf("magic link is invalid or expired")
	}

	now := time.Now().UTC()
	status := string(challenge.Status)
	if challenge.Status == domain.MagicLinkStatusPending && (challenge.ConsumedAt != nil || now.After(challenge.ExpiresAt)) {
		status = "expired"
	} else if challenge.Status == domain.MagicLinkStatusApproved && now.After(challenge.ExpiresAt) {
		status = "expired"
	} else if challenge.Status == domain.MagicLinkStatusConsumed {
		if challenge.ApprovedAt != nil {
			status = "approved"
		} else {
			status = "expired"
		}
	}

	orgName := ""
	if strings.TrimSpace(challenge.TargetOrgID) != "" {
		if orgItem, orgErr := s.deps.Store.GetOrganization(challenge.TargetOrgID); orgErr == nil {
			orgName = strings.TrimSpace(orgItem.Name)
		}
	}

	return MagicLinkInspectResult{
		Status:        status,
		Email:         challenge.Email,
		RequestIP:     challenge.RequestIP,
		RequestDevice: challenge.RequestUA,
		VerifyCode:    challenge.VerifyCode,
		OrgName:       orgName,
		ExpiresAt:     challenge.ExpiresAt,
	}, nil
}

func (s *AuthService) ApproveMagicLink(rawToken, ip, deviceID string) error {
	if s.settings != nil && !s.settings.IsMagicLinkLoginEnabled() {
		return fmt.Errorf("magic link login is disabled")
	}
	attempt := authAttemptAuditContext{
		Kind:       "magic_link_verify",
		Identifier: "",
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return err
	}
	tokenHash := crypto.HashMagicLinkToken(rawToken)
	if tokenHash == "" {
		if limitErr := s.failAuthAttempt(attempt, "empty_token"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("magic link is invalid or expired")
	}
	existing, err := s.deps.Store.GetMagicLinkChallengeByTokenHash(tokenHash)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "invalid_or_expired_token"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("magic link is invalid or expired")
	}
	now := time.Now().UTC()
	if existing.Status != domain.MagicLinkStatusPending || existing.ConsumedAt != nil || now.After(existing.ExpiresAt) {
		if limitErr := s.failAuthAttempt(attempt, "invalid_or_expired_token"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("magic link is invalid or expired")
	}

	user, _, eligErr := s.validateMagicLinkEligibility(existing, now)
	if eligErr != nil {
		return eligErr
	}

	approved, err := s.deps.Store.ApproveMagicLinkChallenge(tokenHash, strings.TrimSpace(ip), now)
	if err != nil {
		return fmt.Errorf("magic link is invalid or expired")
	}
	s.audit.Record(user.ID, user.Role, "auth.magic_link.approve", user.ID, map[string]any{
		"email":         user.Email,
		"target_org_id": strings.TrimSpace(approved.TargetOrgID),
		"request_ip":    strings.TrimSpace(approved.RequestIP),
		"approved_ip":   strings.TrimSpace(ip),
	})
	return nil
}

func (s *AuthService) RejectMagicLink(rawToken, ip, deviceID string) error {
	if s.settings != nil && !s.settings.IsMagicLinkLoginEnabled() {
		return fmt.Errorf("magic link login is disabled")
	}
	attempt := authAttemptAuditContext{
		Kind:       "magic_link_verify",
		Identifier: "",
		IP:         strings.TrimSpace(ip),
		DeviceID:   strings.TrimSpace(deviceID),
	}
	if err := s.checkAuthAttempt(attempt); err != nil {
		return err
	}
	tokenHash := crypto.HashMagicLinkToken(rawToken)
	if tokenHash == "" {
		if limitErr := s.failAuthAttempt(attempt, "empty_token"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("magic link is invalid or expired")
	}
	now := time.Now().UTC()
	rejected, err := s.deps.Store.RejectMagicLinkChallenge(tokenHash, strings.TrimSpace(ip), now)
	if err != nil {
		if limitErr := s.failAuthAttempt(attempt, "invalid_or_expired_token"); limitErr != nil {
			return limitErr
		}
		return fmt.Errorf("magic link is invalid or expired")
	}
	if user, uErr := s.deps.Store.GetUser(rejected.UserID); uErr == nil {
		s.audit.Record(user.ID, user.Role, "auth.magic_link.reject", user.ID, map[string]any{
			"email":         user.Email,
			"target_org_id": strings.TrimSpace(rejected.TargetOrgID),
			"request_ip":    strings.TrimSpace(rejected.RequestIP),
			"rejected_ip":   strings.TrimSpace(ip),
		})
	}
	return nil
}

func (s *AuthService) PollMagicLinkWithRisk(
	pollToken, ip, deviceID string,
	clientRisk riskservice.ClientInfo,
	binding ...settings.DeviceBindingInput,
) (MagicLinkPollResult, error) {
	if s.settings != nil && !s.settings.IsMagicLinkLoginEnabled() {
		return MagicLinkPollResult{}, fmt.Errorf("magic link login is disabled")
	}
	expiresAt, ok := s.verifyMagicLinkPollToken(pollToken, deviceID)
	if !ok {
		return MagicLinkPollResult{}, fmt.Errorf("magic link is invalid or expired")
	}
	now := time.Now().UTC()
	if now.After(expiresAt) {
		return MagicLinkPollResult{Status: "expired"}, nil
	}

	pollTokenHash := crypto.HashMagicLinkToken(pollToken)
	challenge, err := s.deps.Store.GetMagicLinkChallengeByPollTokenHash(pollTokenHash)
	if err != nil {
		// Synthetic anti-enumeration poll token (unknown or ineligible account): stays indistinguishable "pending" until TTL expires.
		return MagicLinkPollResult{Status: "pending"}, nil
	}

	// Origin-binding check: only the originating browser (matching server-issued mysso_device_id cookie) may poll/claim this challenge.
	reqDev := strings.TrimSpace(challenge.RequestDeviceID)
	curDev := strings.TrimSpace(deviceID)
	if reqDev != "" && subtle.ConstantTimeCompare([]byte(reqDev), []byte(curDev)) != 1 {
		return MagicLinkPollResult{}, fmt.Errorf("magic link is invalid or expired")
	}

	if now.After(challenge.ExpiresAt) {
		return MagicLinkPollResult{Status: "expired"}, nil
	}
	switch challenge.Status {
	case domain.MagicLinkStatusPending:
		if challenge.ConsumedAt != nil {
			return MagicLinkPollResult{Status: "expired"}, nil
		}
		return MagicLinkPollResult{Status: "pending"}, nil
	case domain.MagicLinkStatusRejected:
		return MagicLinkPollResult{Status: "rejected"}, nil
	case domain.MagicLinkStatusConsumed:
		return MagicLinkPollResult{Status: "expired"}, nil
	case domain.MagicLinkStatusApproved:
		// Fall through to atomic single-use claim on originating browser.
	default:
		return MagicLinkPollResult{Status: "expired"}, nil
	}

	claimed, err := s.deps.Store.ConsumeApprovedMagicLinkChallenge(pollTokenHash, now)
	if err != nil {
		return MagicLinkPollResult{Status: "expired"}, nil
	}

	user, targetOrg, err := s.validateMagicLinkEligibility(claimed, now)
	if err != nil {
		return MagicLinkPollResult{}, err
	}
	targetOrgID := strings.TrimSpace(claimed.TargetOrgID)

	s.audit.Record(user.ID, user.Role, "auth.magic_link.login", user.ID, map[string]any{
		"email":         user.Email,
		"target_org_id": targetOrgID,
		"ip":            strings.TrimSpace(ip),
		"approved_ip":   strings.TrimSpace(claimed.ApprovedIP),
	})

	// Magic Link proves possession of user.Email; if the user configured a distinct second factor (totp or sms),
	// or if targetOrg / OIDC / user org memberships require strict +mfa ACR, enforce the MFA challenge ceremony in Browser A.
	mfaEnabled := authutil.EffectiveUserMFAEnabled(user)
	mfaMethod := authutil.EffectiveUserMFAMethod(user)
	strictMFARequired := (targetOrg != nil && targetOrg.Settings.RequireMFA) || s.magicLinkContextRequiresStrictMFA(user, claimed.OIDCQuery)
	if mfaEnabled && (mfaMethod != "email" || strictMFARequired) {
		mfaChallenge, mfaErr := s.createMFALoginChallengeWithPrimary(user, targetOrgID, "urn:mysso:acr:magic-link", nil, clientRisk)
		if mfaErr != nil {
			return MagicLinkPollResult{}, mfaErr
		}
		res := PasswordLoginResult{
			RequiresMFA:    true,
			ChallengeToken: mfaChallenge.Token,
			MFAMethod:      mfaChallenge.Method,
			MaskedTarget:   maskMFATarget(mfaChallenge.Method, mfaChallenge.Target),
			OIDCQuery:      claimed.OIDCQuery,
			TargetOrg:      targetOrg,
			User:           user,
		}
		return MagicLinkPollResult{Status: "completed", Login: &res}, nil
	}

	result, err := s.continuePostAuthenticationWithRiskOptions(
		user,
		ip,
		"magic_link",
		"urn:mysso:acr:magic-link",
		clientRisk,
		postAuthRiskOptions{
			TargetOrgID: targetOrgID,
			ForceOrgMFA: (targetOrg != nil && targetOrg.Settings.RequireMFA) || strictMFARequired,
		},
		binding...,
	)
	if err != nil {
		return MagicLinkPollResult{}, err
	}
	result.OIDCQuery = claimed.OIDCQuery
	result.TargetOrg = targetOrg
	return MagicLinkPollResult{Status: "completed", Login: &result}, nil
}
