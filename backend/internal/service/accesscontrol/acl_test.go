package accesscontrol

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestAppUserACLEvaluationPriority(t *testing.T) {
	mem := memory.NewStore()
	svc := New(&deps.Deps{Store: mem})
	now := time.Now().UTC()

	user := domain.User{
		ID:          "u_acl_1",
		Email:       "acl1@example.com",
		DisplayName: "ACL User",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		AccountType: domain.AccountTypePersonal,
		CreatedAt:   now,
	}
	if err := mem.CreateUser(user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	app, err := mem.CreateApp(domain.ClientApp{
		ID:          "app_acl_1",
		Name:        "Restricted App",
		OwnerUserID: "owner_1",
		ClientID:    "cli_acl_1",
		Status:      domain.AppApproved,
		AccessScope: domain.AppAccessScopeRestrictedGroups,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}

	// Without ACL or group binding, user is restricted.
	status, _, _, _, err := svc.EvaluateUserAppAccess(app, user.ID, now)
	if err != nil || status != ConsentAccessStatusRestricted {
		t.Fatalf("expected restricted without ACL, got status=%s err=%v", status, err)
	}

	// Explicit Allow grants access despite restricted_groups.
	if err := mem.UpsertAppUserACL(domain.AppUserACL{
		AppID:     app.ID,
		UserID:    user.ID,
		Effect:    domain.AppUserACLEffectAllow,
		Reason:    "temporary contractor",
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert allow acl: %v", err)
	}
	status, _, _, _, err = svc.EvaluateUserAppAccess(app, user.ID, now)
	if err != nil || status != ConsentAccessStatusNormal {
		t.Fatalf("expected normal with Allow ACL, got status=%s err=%v", status, err)
	}

	// Explicit Deny overrides and returns banned with reason.
	if err := mem.UpsertAppUserACL(domain.AppUserACL{
		AppID:     app.ID,
		UserID:    user.ID,
		Effect:    domain.AppUserACLEffectDeny,
		Reason:    "policy violation",
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert deny acl: %v", err)
	}
	status, reason, _, _, err := svc.EvaluateUserAppAccess(app, user.ID, now)
	if err != nil || status != ConsentAccessStatusBanned || reason != "policy violation" {
		t.Fatalf("expected banned with reason, got status=%s reason=%q err=%v", status, reason, err)
	}

	// Expired Deny no longer blocks.
	past := now.Add(-time.Minute)
	if err := mem.UpsertAppUserACL(domain.AppUserACL{
		AppID:     app.ID,
		UserID:    user.ID,
		Effect:    domain.AppUserACLEffectDeny,
		Reason:    "expired ban",
		ExpiresAt: &past,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert expired deny acl: %v", err)
	}
	status, _, _, _, err = svc.EvaluateUserAppAccess(app, user.ID, now)
	if err != nil || status != ConsentAccessStatusRestricted {
		t.Fatalf("expected restricted after expired deny, got status=%s err=%v", status, err)
	}
}
