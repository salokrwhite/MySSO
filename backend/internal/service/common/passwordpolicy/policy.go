package passwordpolicy

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/store"
)

const (
	DefaultMinLength    = 8
	DefaultMaxLength    = 72
	MinAllowedMinLength = 6
	MaxAllowedMinLength = 64
	MinAllowedMaxLength = 16
	MaxAllowedMaxLength = 72
	MaxHistoryCount     = 20
	MaxPasswordAgeDays  = 3650
)

type Policy struct {
	MinLength            int  `json:"password_min_length"`
	MaxLength            int  `json:"password_max_length"`
	RequireUppercase     bool `json:"password_require_uppercase"`
	RequireLowercase     bool `json:"password_require_lowercase"`
	RequireDigit         bool `json:"password_require_digit"`
	RequireSpecial       bool `json:"password_require_special"`
	ForbidEmailSubstring bool `json:"password_forbid_email_substring"`
	HistoryCount         int  `json:"password_history_count"`
	MaxAgeDays           int  `json:"password_max_age_days"`
}

func DefaultPolicy() Policy {
	return Policy{
		MinLength: DefaultMinLength,
		MaxLength: DefaultMaxLength,
	}
}

func LoadFromStore(st store.Store) Policy {
	if st == nil {
		return DefaultPolicy()
	}
	vals, err := st.GetSettings(
		"password_min_length",
		"password_max_length",
		"password_require_uppercase",
		"password_require_lowercase",
		"password_require_digit",
		"password_require_special",
		"password_forbid_email_substring",
		"password_history_count",
		"password_max_age_days",
	)
	if err != nil {
		return DefaultPolicy()
	}
	parseInt := func(raw string, fallback int) int {
		if n, convErr := strconv.Atoi(strings.TrimSpace(raw)); convErr == nil {
			return n
		}
		return fallback
	}
	parseBool := func(raw string) bool {
		return strings.EqualFold(strings.TrimSpace(raw), "true") || strings.TrimSpace(raw) == "1"
	}
	clamp := func(value, minValue, maxValue int) int {
		if value < minValue {
			return minValue
		}
		if value > maxValue {
			return maxValue
		}
		return value
	}
	return Normalize(Policy{
		MinLength:            clamp(parseInt(vals["password_min_length"], DefaultMinLength), MinAllowedMinLength, MaxAllowedMinLength),
		MaxLength:            clamp(parseInt(vals["password_max_length"], DefaultMaxLength), MinAllowedMaxLength, MaxAllowedMaxLength),
		RequireUppercase:     parseBool(vals["password_require_uppercase"]),
		RequireLowercase:     parseBool(vals["password_require_lowercase"]),
		RequireDigit:         parseBool(vals["password_require_digit"]),
		RequireSpecial:       parseBool(vals["password_require_special"]),
		ForbidEmailSubstring: parseBool(vals["password_forbid_email_substring"]),
		HistoryCount:         parseInt(vals["password_history_count"], 0),
		MaxAgeDays:           parseInt(vals["password_max_age_days"], 0),
	})
}

func Normalize(p Policy) Policy {
	if p.MinLength == 0 {
		p.MinLength = DefaultMinLength
	}
	if p.MinLength < MinAllowedMinLength {
		p.MinLength = MinAllowedMinLength
	}
	if p.MinLength > MaxAllowedMinLength {
		p.MinLength = MaxAllowedMinLength
	}
	if p.MaxLength == 0 {
		p.MaxLength = DefaultMaxLength
	}
	if p.MaxLength < MinAllowedMaxLength {
		p.MaxLength = MinAllowedMaxLength
	}
	if p.MaxLength > MaxAllowedMaxLength {
		p.MaxLength = MaxAllowedMaxLength
	}
	if p.MaxLength < p.MinLength {
		p.MaxLength = p.MinLength
	}
	if p.HistoryCount < 0 {
		p.HistoryCount = 0
	}
	if p.HistoryCount > MaxHistoryCount {
		p.HistoryCount = MaxHistoryCount
	}
	if p.MaxAgeDays < 0 {
		p.MaxAgeDays = 0
	}
	if p.MaxAgeDays > MaxPasswordAgeDays {
		p.MaxAgeDays = MaxPasswordAgeDays
	}
	return p
}

func ValidatePassword(password, email string, policy Policy) error {
	p := Normalize(policy)
	trimmed := strings.TrimSpace(password)
	runeCount := utf8.RuneCountInString(trimmed)
	if runeCount < p.MinLength {
		return fmt.Errorf("password must be at least %d characters", p.MinLength)
	}
	if runeCount > p.MaxLength || len(trimmed) > MaxAllowedMaxLength {
		return fmt.Errorf("password must be at most %d characters", p.MaxLength)
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range trimmed {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if p.RequireUppercase && !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if p.RequireLowercase && !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if p.RequireDigit && !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if p.RequireSpecial && !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}
	if p.ForbidEmailSubstring {
		lowerPwd := strings.ToLower(trimmed)
		lowerEmail := strings.ToLower(strings.TrimSpace(email))
		if lowerEmail != "" {
			localPart := lowerEmail
			if at := strings.IndexByte(lowerEmail, '@'); at > 0 {
				localPart = lowerEmail[:at]
			}
			if len(localPart) >= 3 && strings.Contains(lowerPwd, localPart) {
				return fmt.Errorf("password must not contain your email username")
			}
		}
	}
	return nil
}

// CheckPasswordHistory ensures rawPassword does not match currentHash or any of the last historyCount hashes.
func CheckPasswordHistory(st store.Store, userID, rawPassword, currentHash string, historyCount int) error {
	if currentHash != "" && security.VerifyPassword(rawPassword, currentHash) {
		return fmt.Errorf("new password must be different from current password")
	}
	if st == nil || strings.TrimSpace(userID) == "" || historyCount <= 0 {
		return nil
	}
	histories, err := st.ListRecentUserPasswordHistories(userID, historyCount)
	if err != nil {
		return err
	}
	for _, h := range histories {
		if h.PasswordHash != "" && security.VerifyPassword(rawPassword, h.PasswordHash) {
			return fmt.Errorf("new password must not match any of your last %d passwords", historyCount)
		}
	}
	return nil
}

// RecordPasswordHistory appends newHash to user_password_histories and prunes older entries beyond max(historyCount, 20).
func RecordPasswordHistory(st store.Store, userID, newHash string, historyCount int) {
	if st == nil || strings.TrimSpace(userID) == "" || strings.TrimSpace(newHash) == "" {
		return
	}
	keep := historyCount
	if keep < MaxHistoryCount {
		keep = MaxHistoryCount
	}
	_ = st.AppendUserPasswordHistory(domain.UserPasswordHistory{
		ID:           uuid.NewString(),
		UserID:       userID,
		PasswordHash: newHash,
		CreatedAt:    time.Now().UTC(),
	})
	_ = st.PruneUserPasswordHistories(userID, keep)
}

// ResolveEffectiveMaxAgeDays returns org-level PasswordMaxAgeDays for active org managed accounts when > 0,
// otherwise falls back to platformMaxAgeDays.
func ResolveEffectiveMaxAgeDays(st store.Store, user domain.User, platformMaxAgeDays int) int {
	if platformMaxAgeDays < 0 {
		platformMaxAgeDays = 0
	}
	if st != nil && user.AccountType == domain.AccountTypeManaged && strings.TrimSpace(user.HomeOrgID) != "" {
		if orgItem, err := st.GetOrganization(strings.TrimSpace(user.HomeOrgID)); err == nil &&
			orgItem.Status == domain.OrgStatusActive &&
			orgItem.Settings.PasswordMaxAgeDays > 0 {
			return orgItem.Settings.PasswordMaxAgeDays
		}
	}
	return platformMaxAgeDays
}

// IsPasswordExpired returns (true, ageDays) only when maxAgeDays > 0, user.PasswordChangedAt != nil,
// and elapsed time >= maxAgeDays * 24h. Legacy users with NULL PasswordChangedAt are never treated as expired.
func IsPasswordExpired(user domain.User, maxAgeDays int, now time.Time) (bool, int) {
	if maxAgeDays <= 0 || user.PasswordChangedAt == nil || user.PasswordChangedAt.IsZero() {
		return false, 0
	}
	elapsed := now.UTC().Sub(user.PasswordChangedAt.UTC())
	if elapsed < 0 {
		return false, 0
	}
	ageDays := int(elapsed / (24 * time.Hour))
	if elapsed >= time.Duration(maxAgeDays)*24*time.Hour {
		return true, ageDays
	}
	return false, ageDays
}
