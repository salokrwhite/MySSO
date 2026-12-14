package org

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestOrgAuditLogRecordingAndIsolation(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := NewService(st, rbacSvc)

	now := time.Now().UTC()
	actor := domain.User{
		ID:          "user_actor",
		Email:       "actor@example.com",
		DisplayName: "Alice Admin",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	if err := st.CreateUser(actor); err != nil {
		t.Fatalf("create actor: %v", err)
	}

	orgSvc.RecordOrgAuditLog("org_1", actor.ID, "org.app.create", "app", "app_1", map[string]any{"name": "Portal"})
	orgSvc.RecordOrgAuditLog("org_1", actor.ID, "org.settings.update", "organization", "org_1", map[string]any{"name": "Org One"})
	orgSvc.RecordOrgAuditLog("org_2", actor.ID, "org.group.create", "group", "grp_2", map[string]any{"name": "Other Org Group"})

	views1, total1, err := orgSvc.ListOrgAccessLogViews("org_1", 1, 10)
	if err != nil {
		t.Fatalf("list org_1 logs: %v", err)
	}
	if total1 != 2 || len(views1) != 2 {
		t.Fatalf("expected 2 logs for org_1, got total=%d len=%d", total1, len(views1))
	}
	if views1[0].ActorName != "Alice Admin" || views1[0].ActorEmail != "actor@example.com" {
		t.Fatalf("expected actor enrichment, got name=%q email=%q", views1[0].ActorName, views1[0].ActorEmail)
	}

	views2, total2, err := orgSvc.ListOrgAccessLogViews("org_2", 1, 10)
	if err != nil {
		t.Fatalf("list org_2 logs: %v", err)
	}
	if total2 != 1 || len(views2) != 1 || views2[0].Action != "org.group.create" {
		t.Fatalf("expected 1 isolated log for org_2, got total=%d views=%+v", total2, views2)
	}
}
