package auth

import (
	"fmt"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestLoginMethodFromACRPreservesQRLogin(t *testing.T) {
	cases := []struct {
		acr  string
		want string
	}{
		{"urn:mysso:acr:qr-login", "qr_login"},
		{"urn:mysso:acr:qr-login+mfa", "qr_login"},
		{"urn:mysso:acr:passkey", "passkey"},
		{"urn:mysso:acr:email-otp+mfa", "email_otp"},
		{"urn:mysso:acr:sms-otp", "sms_otp"},
		{"urn:mysso:acr:magic-link+mfa", "magic_link"},
		{"urn:mysso:acr:password", "password"},
		{"", "password"},
	}
	for _, tc := range cases {
		if got := authutil.LoginMethodFromACR(tc.acr); got != tc.want {
			t.Fatalf("LoginMethodFromACR(%q) = %q, want %q", tc.acr, got, tc.want)
		}
		if got := deriveLoginMethodFromACR(tc.acr); got != tc.want {
			t.Fatalf("deriveLoginMethodFromACR(%q) = %q, want %q", tc.acr, got, tc.want)
		}
	}
}

func TestSessionPaginationPushesIdleCutoffAndAvoidsOrg100CapTruncation(t *testing.T) {
	mem := memory.NewStore()
	_ = mem.UpsertSettings(map[string]string{"session_idle_timeout_minutes": "10"})
	d := &deps.Deps{Store: mem, Cfg: &config.Config{}}
	authSvc := New(d, audit.New(d), settings.New(d), nil)
	now := time.Now().UTC()

	org := domain.Organization{
		ID:        "org_scale_sess",
		Slug:      "org-scale-sess",
		Name:      "Org Scale",
		Status:    domain.OrgStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = mem.CreateOrganization(org)

	outOfScopeUser := domain.User{
		ID:          "u_out_scope",
		Email:       "out@org.test",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   org.ID,
		CreatedAt:   now,
	}
	inScopeUser := domain.User{
		ID:          "u_in_scope",
		Email:       "in@org.test",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypeManaged,
		HomeOrgID:   org.ID,
		CreatedAt:   now,
	}
	_ = mem.CreateUser(outOfScopeUser)
	_ = mem.CreateUser(inScopeUser)

	// Insert 110 recent sessions for out-of-scope user so they would previously fill the first 100 rows.
	for i := 0; i < 110; i++ {
		lastSeen := now.Add(-1 * time.Minute)
		_ = mem.CreateSession(domain.Session{
			Token:           fmt.Sprintf("tok_out_%d", i),
			UserID:          outOfScopeUser.ID,
			Role:            domain.RoleUser,
			ActiveOrgID:     org.ID,
			AuthenticatedAt: now.Add(-2 * time.Minute),
			LastSeenAt:      &lastSeen,
			ExpiresAt:       now.Add(time.Hour),
		})
	}
	// Insert 1 idle-expired session and 1 older active session for in-scope user.
	idleLastSeen := now.Add(-30 * time.Minute)
	_ = mem.CreateSession(domain.Session{
		Token:           "tok_in_idle",
		UserID:          inScopeUser.ID,
		Role:            domain.RoleUser,
		ActiveOrgID:     org.ID,
		AuthenticatedAt: now.Add(-40 * time.Minute),
		LastSeenAt:      &idleLastSeen,
		ExpiresAt:       now.Add(time.Hour),
	})
	activeOldSeen := now.Add(-5 * time.Minute)
	_ = mem.CreateSession(domain.Session{
		Token:           "tok_in_active",
		UserID:          inScopeUser.ID,
		Role:            domain.RoleUser,
		ActiveOrgID:     org.ID,
		AuthenticatedAt: now.Add(-8 * time.Minute),
		LastSeenAt:      &activeOldSeen,
		ExpiresAt:       now.Add(time.Hour),
	})

	// Department-scoped admin must find inScopeUser's active session even though >100 newer out-of-scope sessions exist,
	// and idle-expired session must be excluded from both items and total.
	items, total, err := authSvc.ListOrgSessions(org.ID, map[string]bool{inScopeUser.ID: true}, false, 1, 20, "", "")
	if err != nil {
		t.Fatalf("ListOrgSessions failed: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 active in-scope session (total=1), got len=%d total=%d", len(items), total)
	}
	if items[0].UserID != inScopeUser.ID {
		t.Fatalf("expected session for %s, got %s", inScopeUser.ID, items[0].UserID)
	}

	// ListAdminSessions for inScopeUser must also report total=1 (excluding idle-expired session).
	adminItems, adminTotal, err := authSvc.ListAdminSessions(1, 20, inScopeUser.ID, "", "", "")
	if err != nil {
		t.Fatalf("ListAdminSessions failed: %v", err)
	}
	if adminTotal != 1 || len(adminItems) != 1 {
		t.Fatalf("expected ListAdminSessions total=1 len=1, got total=%d len=%d", adminTotal, len(adminItems))
	}
}
