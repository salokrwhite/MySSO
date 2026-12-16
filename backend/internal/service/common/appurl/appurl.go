package appurl

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"mysso/backend/internal/domain"
)

var (
	ErrForbidden                 = errors.New("forbidden")
	ErrAppSecretRequiresApproval = errors.New("app secret can only be created after approval")
	ErrInvalidClientCredentials  = errors.New("invalid client credentials")
)

func isSafeHTTPRedirectTarget(u *url.URL) bool {
	if u == nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	return scheme == "http" || scheme == "https"
}

func BuildAuthorizeRedirect(baseRedirect, code, state string) string {
	u, err := url.Parse(strings.TrimSpace(baseRedirect))
	if err != nil || !isSafeHTTPRedirectTarget(u) {
		return "/login"
	}
	query := u.Query()
	query.Set("code", code)
	if state != "" {
		query.Set("state", state)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func BuildAuthorizeErrorRedirect(baseRedirect, errorCode, description, state string) string {
	u, err := url.Parse(strings.TrimSpace(baseRedirect))
	if err != nil || !isSafeHTTPRedirectTarget(u) {
		return "/login"
	}
	query := u.Query()
	if strings.TrimSpace(errorCode) != "" {
		query.Set("error", strings.TrimSpace(errorCode))
	}
	if strings.TrimSpace(description) != "" {
		query.Set("error_description", strings.TrimSpace(description))
	}
	if state != "" {
		query.Set("state", state)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func UploadOwnerScopeToken(scopeID string) string {
	trimmed := strings.TrimSpace(scopeID)
	if trimmed == "" {
		return "global"
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:8])
}

var allowedUploadSubDirs = map[string]struct{}{
	"app-icons":   {},
	"avatars":     {},
	"org-avatars": {},
	"site-logos":  {},
}

func expectedUploadSubDirForCategory(categoryBase string) string {
	switch {
	case strings.HasPrefix(categoryBase, "app-icon"):
		return "app-icons"
	case strings.HasPrefix(categoryBase, "user-avatar"):
		return "avatars"
	case strings.HasPrefix(categoryBase, "org-avatar"):
		return "org-avatars"
	case strings.HasPrefix(categoryBase, "site-logo"):
		return "site-logos"
	default:
		return ""
	}
}

func parseSafeUploadRelPath(rel string) (subDir string, filename string, ok bool) {
	if rel == "" || strings.Contains(rel, "\\") || strings.Contains(rel, "..") || strings.HasPrefix(rel, "/") || strings.HasSuffix(rel, "/") {
		return "", "", false
	}
	parts := strings.Split(rel, "/")
	switch len(parts) {
	case 1:
		name := parts[0]
		if name == "" || name == "." || name == ".." {
			return "", "", false
		}
		return "", name, true
	case 2:
		dir, name := parts[0], parts[1]
		if _, allowed := allowedUploadSubDirs[dir]; !allowed {
			return "", "", false
		}
		if name == "" || name == "." || name == ".." {
			return "", "", false
		}
		return dir, name, true
	default:
		return "", "", false
	}
}

// ValidateSafeImageAssetURLForOwner validates an image URL and, for /uploads/ paths, prevents referencing
// other categories (like site-logo- or user-avatar-) or another owner's scoped upload prefix.
func ValidateSafeImageAssetURLForOwner(raw string, requiredScopedPrefix string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.ContainsAny(trimmed, "\r\n\x00\\") {
		return "", fmt.Errorf("image url contains invalid characters")
	}
	if strings.HasPrefix(trimmed, "/uploads/") {
		rel := strings.TrimPrefix(trimmed, "/uploads/")
		subDir, filename, ok := parseSafeUploadRelPath(rel)
		if !ok {
			return "", fmt.Errorf("invalid uploaded image path")
		}
		if requiredScopedPrefix != "" {
			// Disallow cross-category references (e.g. referencing site-logo-* or user-avatar-* as an app icon)
			// and disallow referencing another tenant's scoped prefix (app-icon-<otherScope>__*).
			categoryBase := requiredScopedPrefix
			if idx := strings.Index(requiredScopedPrefix, "__"); idx > 0 {
				if dashIdx := strings.LastIndex(requiredScopedPrefix[:idx], "-"); dashIdx > 0 {
					categoryBase = requiredScopedPrefix[:dashIdx+1]
				}
			}
			if subDir != "" {
				expectedDir := expectedUploadSubDirForCategory(categoryBase)
				if expectedDir != "" && subDir != expectedDir {
					return "", fmt.Errorf("uploaded image category mismatch")
				}
			}
			if !strings.HasPrefix(filename, categoryBase) {
				return "", fmt.Errorf("uploaded image category mismatch")
			}
			if strings.Contains(filename, "__") && !strings.HasPrefix(filename, requiredScopedPrefix) {
				return "", fmt.Errorf("uploaded image belongs to another scope")
			}
		}
		if subDir != "" {
			return "/uploads/" + subDir + "/" + filename, nil
		}
		return "/uploads/" + filename, nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("image url must be an http/https URL or /uploads/ path")
	}
	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("image url must use http or https scheme")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("image url must not include credentials")
	}
	return trimmed, nil
}

func RemoveReplacedUploadedFileWithPrefix(previousURL, nextURL, requiredPrefix string) {
	previousURL = strings.TrimSpace(previousURL)
	nextURL = strings.TrimSpace(nextURL)
	if previousURL == "" || previousURL == nextURL || !strings.HasPrefix(previousURL, "/uploads/") {
		return
	}
	rel := strings.TrimPrefix(previousURL, "/uploads/")
	subDir, filename, ok := parseSafeUploadRelPath(rel)
	if !ok {
		return
	}
	if requiredPrefix != "" && !strings.HasPrefix(filename, requiredPrefix) {
		return
	}
	if subDir != "" {
		_ = os.Remove(filepath.Join("uploads", subDir, filename))
		return
	}
	_ = os.Remove(filepath.Join("uploads", filename))
}

func BuildAppCreateAuditDetail(app domain.ClientApp) map[string]any {
	return map[string]any{
		"name":                      app.Name,
		"icon_url":                  app.IconURL,
		"description":               app.Description,
		"redirect_uris":             app.RedirectURIs,
		"post_logout_redirect_uris": app.PostLogoutRedirectURIs,
		"frontchannel_logout_uri":   app.FrontChannelLogoutURI,
		"allow_get_session_logout":  app.AllowGetSessionLogout,
		"scopes":                    app.Scopes,
		"grant_types":               app.EffectiveGrantTypes(),
		"allowed_audiences":         app.AllowedAudiences,
		"status":                    app.Status,
	}
}

func BuildAppChangeDetails(before, after domain.ClientApp) []map[string]any {
	changes := make([]map[string]any, 0)
	appendChange := func(field string, previous any, current any, changed bool) {
		if !changed {
			return
		}
		changes = append(changes, map[string]any{
			"field":  field,
			"before": previous,
			"after":  current,
		})
	}

	appendChange("name", before.Name, after.Name, before.Name != after.Name)
	appendChange("icon_url", before.IconURL, after.IconURL, before.IconURL != after.IconURL)
	appendChange("description", before.Description, after.Description, before.Description != after.Description)
	appendChange("redirect_uris", before.RedirectURIs, after.RedirectURIs, !stringSlicesEqual(before.RedirectURIs, after.RedirectURIs))
	appendChange("post_logout_redirect_uris", before.PostLogoutRedirectURIs, after.PostLogoutRedirectURIs, !stringSlicesEqual(before.PostLogoutRedirectURIs, after.PostLogoutRedirectURIs))
	appendChange("frontchannel_logout_uri", before.FrontChannelLogoutURI, after.FrontChannelLogoutURI, before.FrontChannelLogoutURI != after.FrontChannelLogoutURI)
	appendChange("allow_get_session_logout", before.AllowGetSessionLogout, after.AllowGetSessionLogout, before.AllowGetSessionLogout != after.AllowGetSessionLogout)
	appendChange("scopes", before.Scopes, after.Scopes, !stringSlicesEqual(before.Scopes, after.Scopes))
	appendChange("grant_types", before.EffectiveGrantTypes(), after.EffectiveGrantTypes(), !stringSlicesEqual(before.EffectiveGrantTypes(), after.EffectiveGrantTypes()))
	appendChange("allowed_audiences", before.AllowedAudiences, after.AllowedAudiences, !stringSlicesEqual(before.AllowedAudiences, after.AllowedAudiences))
	appendChange("status", before.Status, after.Status, before.Status != after.Status)
	appendChange("review_comment", before.ReviewComment, after.ReviewComment, before.ReviewComment != after.ReviewComment)

	return changes
}

func NormalizeAppGrantTypes(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return []string{"authorization_code", "refresh_token"}, nil
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	hasPrimary := false
	for _, item := range raw {
		g := strings.ToLower(strings.TrimSpace(item))
		if g == "" {
			continue
		}
		switch g {
		case "authorization_code", "client_credentials":
			hasPrimary = true
		case "refresh_token":
		default:
			return nil, fmt.Errorf("unsupported grant_type: %s", g)
		}
		if _, dup := seen[g]; dup {
			continue
		}
		seen[g] = struct{}{}
		out = append(out, g)
	}
	if len(out) == 0 {
		return []string{"authorization_code", "refresh_token"}, nil
	}
	if !hasPrimary {
		return nil, fmt.Errorf("at least one primary grant_type (authorization_code or client_credentials) is required")
	}
	return out, nil
}

func NormalizeAppOAuthURLs(redirectURIs, postLogoutRedirectURIs []string, frontChannelLogoutURI string) ([]string, []string, string, error) {
	normalizedRedirects, err := normalizeAppCallbackURLs(redirectURIs)
	if err != nil {
		return nil, nil, "", fmt.Errorf("invalid redirect_uris: %w", err)
	}
	normalizedPostLogout, err := normalizeAppCallbackURLs(postLogoutRedirectURIs)
	if err != nil {
		return nil, nil, "", fmt.Errorf("invalid post_logout_redirect_uris: %w", err)
	}
	normalizedFrontChannel, err := normalizeFrontChannelLogoutURL(frontChannelLogoutURI, normalizedRedirects, normalizedPostLogout)
	if err != nil {
		return nil, nil, "", err
	}
	return normalizedRedirects, normalizedPostLogout, normalizedFrontChannel, nil
}

func IsSafeFrontChannelLogoutURL(value string, redirectURIs, postLogoutRedirectURIs []string) bool {
	normalized, err := normalizeAbsoluteHTTPURL(value)
	if err != nil || normalized == "" {
		return false
	}
	return matchesAllowedAppOrigin(normalized, redirectURIs, postLogoutRedirectURIs)
}

func stringSlicesEqual(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func normalizeAppCallbackURLs(values []string) ([]string, error) {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		item, err := normalizeAbsoluteHTTPURL(raw)
		if err != nil {
			return nil, err
		}
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		normalized = append(normalized, item)
	}
	return normalized, nil
}

func normalizeFrontChannelLogoutURL(value string, redirectURIs, postLogoutRedirectURIs []string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	normalized, err := normalizeAbsoluteHTTPURL(value)
	if err != nil {
		return "", fmt.Errorf("invalid frontchannel_logout_uri: %w", err)
	}
	if !matchesAllowedAppOrigin(normalized, redirectURIs, postLogoutRedirectURIs) {
		return "", fmt.Errorf("invalid frontchannel_logout_uri: origin must match a registered redirect URI")
	}
	return normalized, nil
}

func matchesAllowedAppOrigin(target string, redirectURIs, postLogoutRedirectURIs []string) bool {
	targetOrigin, ok := normalizedURLOrigin(target)
	if !ok {
		return false
	}
	allowed := append(slices.Clone(redirectURIs), postLogoutRedirectURIs...)
	for _, candidate := range allowed {
		candidateOrigin, ok := normalizedURLOrigin(candidate)
		if ok && candidateOrigin == targetOrigin {
			return true
		}
	}
	return false
}

func normalizeAbsoluteHTTPURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("must be a valid absolute URL")
	}
	if !parsed.IsAbs() {
		return "", fmt.Errorf("must be an absolute URL")
	}
	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	if scheme != "https" && scheme != "http" {
		return "", fmt.Errorf("only http and https URLs are allowed")
	}
	if parsed.Host == "" || strings.TrimSpace(parsed.Hostname()) == "" {
		return "", fmt.Errorf("host is required")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("username and password are not allowed")
	}
	if parsed.Fragment != "" {
		return "", fmt.Errorf("fragments are not allowed")
	}
	return parsed.String(), nil
}

func normalizedURLOrigin(value string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil {
		return "", false
	}
	scheme := strings.ToLower(strings.TrimSpace(parsed.Scheme))
	if scheme != "https" && scheme != "http" {
		return "", false
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host), true
}
