package passwordpolicy

import (
	"strings"
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
	"mysso/backend/internal/store/memory"
)

func TestValidatePasswordComplexity(t *testing.T) {
	policy := Policy{
		MinLength:            10,
		MaxLength:            32,
		RequireUppercase:     true,
		RequireLowercase:     true,
		RequireDigit:         true,
		RequireSpecial:       true,
		ForbidEmailSubstring: true,
	}

	cases := []struct {
		name     string
		password string
		email    string
		wantErr  string
	}{
		{"too_short", "Aa1!short", "alice@example.com", "at least 10"},
		{"too_long", "Aa1!" + strings.Repeat("x", 30), "alice@example.com", "at most 32"},
		{"no_upper", "lowercase1!pass", "alice@example.com", "uppercase"},
		{"no_lower", "UPPERCASE1!PASS", "alice@example.com", "lowercase"},
		{"no_digit", "NoDigitPass!@#", "alice@example.com", "digit"},
		{"no_special", "NoSpecial1234", "alice@example.com", "special"},
		{"contains_email_local", "MyAlice123!@#", "alice@example.com", "email username"},
		{"valid_complex", "Str0ng!Pass#99", "alice@example.com", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePassword(tc.password, tc.email, policy)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected valid password, got err: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCheckAndRecordPasswordHistory(t *testing.T) {
	st := memory.NewStore()
	userID := "usr_hist_1"
	h1, _ := security.HashPassword("FirstPass1!")
	h2, _ := security.HashPassword("SecondPass2!")
	h3, _ := security.HashPassword("ThirdPass3!")

	RecordPasswordHistory(st, userID, h1, 2)
	RecordPasswordHistory(st, userID, h2, 2)
	RecordPasswordHistory(st, userID, h3, 2)

	// Matches current password -> blocked
	if err := CheckPasswordHistory(st, userID, "ThirdPass3!", h3, 2); err == nil {
		t.Fatalf("expected current password match to fail")
	}
	// Matches 2nd most recent -> blocked when historyCount=2
	if err := CheckPasswordHistory(st, userID, "SecondPass2!", h3, 2); err == nil {
		t.Fatalf("expected history match to fail")
	}
	// Older than last 2 -> allowed
	if err := CheckPasswordHistory(st, userID, "FirstPass1!", h3, 2); err != nil {
		t.Fatalf("expected password older than history window to be allowed, got %v", err)
	}
	// Fresh password -> allowed
	if err := CheckPasswordHistory(st, userID, "BrandNewPass4!", h3, 2); err != nil {
		t.Fatalf("expected fresh password to be allowed, got %v", err)
	}
}

func TestIsPasswordExpiredAndLegacyNull(t *testing.T) {
	now := time.Now().UTC()

	// Legacy user with NULL PasswordChangedAt never expires
	legacyUser := domain.User{ID: "u1", PasswordChangedAt: nil}
	if expired, _ := IsPasswordExpired(legacyUser, 90, now); expired {
		t.Fatalf("legacy user with NULL password_changed_at must not expire")
	}

	// maxAgeDays == 0 never expires
	oldTime := now.Add(-365 * 24 * time.Hour)
	oldUser := domain.User{ID: "u2", PasswordChangedAt: &oldTime}
	if expired, _ := IsPasswordExpired(oldUser, 0, now); expired {
		t.Fatalf("maxAgeDays=0 must never expire")
	}

	// Within window -> not expired
	recentTime := now.Add(-89 * 24 * time.Hour)
	recentUser := domain.User{ID: "u3", PasswordChangedAt: &recentTime}
	if expired, age := IsPasswordExpired(recentUser, 90, now); expired || age != 89 {
		t.Fatalf("expected not expired with age=89, got expired=%v age=%d", expired, age)
	}

	// Past window -> expired
	expiredTime := now.Add(-91 * 24 * time.Hour)
	expiredUser := domain.User{ID: "u4", PasswordChangedAt: &expiredTime}
	if expired, age := IsPasswordExpired(expiredUser, 90, now); !expired || age != 91 {
		t.Fatalf("expected expired with age=91, got expired=%v age=%d", expired, age)
	}
}

func TestResolveEffectiveMaxAgeDaysOrgOverride(t *testing.T) {
	st := memory.NewStore()
	org := domain.Organization{
		ID:     "org_pwd_1",
		Slug:   "pwd-org",
		Name:   "Pwd Org",
		Status: domain.OrgStatusActive,
		Settings: domain.OrgSettings{
			PasswordMaxAgeDays: 30,
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := st.CreateOrganization(org); err != nil {
		t.Fatalf("create org: %v", err)
	}

	managedUser := domain.User{
		ID:          "u_managed",
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   org.ID,
	}
	if got := ResolveEffectiveMaxAgeDays(st, managedUser, 90); got != 30 {
		t.Fatalf("expected org override 30, got %d", got)
	}

	personalUser := domain.User{
		ID:          "u_personal",
		AccountType: domain.AccountTypePersonal,
	}
	if got := ResolveEffectiveMaxAgeDays(st, personalUser, 90); got != 90 {
		t.Fatalf("expected platform default 90 for personal user, got %d", got)
	}
}
