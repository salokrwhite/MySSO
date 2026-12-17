package org

import (
	"testing"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store/memory"
)

func TestCancelOrganizationDeletionPreservesPendingInvitations(t *testing.T) {
	st := memory.NewStore()
	orgSvc := NewService(st, rbac.NewService(st))
	now := time.Now().UTC()
	owner := domain.User{
		ID:          "owner_cancel_inv",
		Email:       "owner-cancel@example.com",
		DisplayName: "Owner",
		Role:        domain.RoleUser,
		Status:      domain.UserActive,
		CreatedAt:   now,
	}
	if err := st.CreateUser(owner); err != nil {
		t.Fatalf("create owner: %v", err)
	}
	orgItem, err := orgSvc.CreateOrganization(owner.ID, "Cancel Inv Org", "cancel-inv-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	if _, err := orgSvc.RequestOrganizationDeletion(orgItem.ID, owner.ID, orgItem.Name); err != nil {
		t.Fatalf("request deletion: %v", err)
	}
	invitation := domain.OrgInvitation{
		ID:        "inv_cancel_preserve",
		OrgID:     orgItem.ID,
		Email:     "pending@example.com",
		Token:     "tok_cancel_preserve",
		Status:    domain.OrgInvitationPending,
		ExpiresAt: now.Add(time.Hour),
		CreatedAt: now,
	}
	if err := st.CreateOrgInvitation(invitation); err != nil {
		t.Fatalf("create invitation: %v", err)
	}
	if _, err := orgSvc.CancelOrganizationDeletion(orgItem.ID, owner.ID); err != nil {
		t.Fatalf("cancel deletion: %v", err)
	}
	got, err := st.GetOrgInvitationByID(invitation.ID)
	if err != nil {
		t.Fatalf("expected pending invitation to be preserved after cancel, got error: %v", err)
	}
	if got.Status != domain.OrgInvitationPending {
		t.Fatalf("expected invitation to remain pending, got %s", got.Status)
	}
}
