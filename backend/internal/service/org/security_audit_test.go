package org_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/org"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestDNSTXTEmailDomainOwnershipAndVerifiedManagedAccountPolicy(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	var adminUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			adminUser = u
			break
		}
	}

	orgA, err := orgSvc.CreateOrganization(adminUser.ID, "Acme Enterprise", "acme-ent", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	orgB, err := orgSvc.CreateOrganization(adminUser.ID, "Rival Corp", "rival-corp", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgB: %v", err)
	}

	// 1. Managed accounts MUST be rejected on unverified domains and public email domains.
	if _, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgA.ID, "bob@acme.io", "Bob", "Password123!", "E100", "Dev", "", nil); err == nil {
		t.Fatalf("expected creating managed member on unverified domain acme.io to be rejected")
	}
	if _, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgA.ID, "bob@gmail.com", "Bob", "Password123!", "E100", "Dev", "", nil); err == nil {
		t.Fatalf("expected creating managed member on public email domain gmail.com to be rejected")
	}
	checkUnverified, err := orgSvc.CheckManagedMemberEmail(orgA.ID, "bob@acme.io")
	if err != nil {
		t.Fatalf("check managed email: %v", err)
	}
	if checkUnverified.DomainVerified {
		t.Fatalf("expected DomainVerified=false before DNS TXT verification")
	}

	// 2. Add pending email domain acme.io; rival org cannot DoS-lock pending claim and gets its own distinct token.
	claim, err := orgSvc.AddOrgEmailDomain(orgA.ID, "acme.io")
	if err != nil {
		t.Fatalf("add org email domain: %v", err)
	}
	if claim.Status != domain.OrgEmailDomainPending || claim.VerificationToken == "" {
		t.Fatalf("expected pending domain claim with token, got %+v", claim)
	}
	// Pending (unverified) claim still MUST NOT permit managed account creation.
	if _, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgA.ID, "bob@acme.io", "Bob", "Password123!", "E100", "Dev", "", nil); err == nil {
		t.Fatalf("expected pending unverified domain to still reject managed account creation")
	}
	claimB, err := orgSvc.AddOrgEmailDomain(orgB.ID, "acme.io")
	if err != nil {
		t.Fatalf("expected concurrent pending claim by rival org not to DoS-lock domain, got: %v", err)
	}
	if claimB.VerificationToken == claim.VerificationToken {
		t.Fatalf("expected distinct verification tokens across orgs")
	}

	// Mismatched DNS TXT record must fail verification.
	orgSvc.SetLookupTXTFunc(func(_ context.Context, _ string) ([]string, error) {
		return []string{"mysso-site-verification=wrong-token"}, nil
	})
	if _, _, err := orgSvc.VerifyOrgEmailDomain(orgA.ID, "acme.io"); err == nil {
		t.Fatalf("expected DNS TXT mismatch to fail verification")
	}

	// Matching DNS TXT record verifies domain and purges rival org's pending claim.
	orgSvc.SetLookupTXTFunc(func(_ context.Context, host string) ([]string, error) {
		if host != "_mysso-verify.acme.io" {
			return nil, fmt.Errorf("unexpected host %s", host)
		}
		return []string{claim.DNSTXTValue}, nil
	})
	verifiedRec, updatedOrg, err := orgSvc.VerifyOrgEmailDomain(orgA.ID, "acme.io")
	if err != nil {
		t.Fatalf("verify org email domain failed: %v", err)
	}
	if verifiedRec.Status != domain.OrgEmailDomainVerified || len(updatedOrg.Settings.AllowedEmailDomains) != 1 {
		t.Fatalf("expected verified domain synced to org settings, got rec=%+v org=%+v", verifiedRec, updatedOrg.Settings)
	}
	if _, err := orgSvc.AddOrgEmailDomain(orgB.ID, "acme.io"); err == nil {
		t.Fatalf("expected rival org claim on verified domain to be rejected")
	}
	if _, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgB.ID, "hijack@acme.io", "Hijack", "Password123!", "", "", "", nil); err == nil {
		t.Fatalf("expected rival org creating managed account on Org A verified domain to be rejected")
	}

	// 3. Now Org A can create managed accounts on verified acme.io with EmailVerified=true.
	managedMember, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgA.ID, "bob@acme.io", "Bob", "Password123!", "E100", "Dev", "", nil)
	if err != nil {
		t.Fatalf("create managed member on verified domain: %v", err)
	}
	bob, err := st.GetUser(managedMember.UserID)
	if err != nil || !bob.EmailVerified {
		t.Fatalf("expected managed user on verified domain to have EmailVerified=true, got err=%v user=%+v", err, bob)
	}

	externalApp, err := st.CreateApp(domain.ClientApp{
		ID:           "app_external",
		Name:         "Third Party SaaS",
		OrgID:        orgB.ID,
		ClientID:     "client_third_party",
		RedirectURIs: []string{"https://saas.example.com/cb"},
		Scopes:       []string{"openid", "email"},
		Status:       domain.AppApproved,
		AccessScope:  domain.AppAccessScopeAllUsers,
	})
	if err != nil {
		t.Fatalf("create external app: %v", err)
	}

	cfg := config.Default()
	cfg.OIDC.FirstPartyClientID = "first-party-portal"
	d := &deps.Deps{Store: st, Cfg: &cfg}
	acSvc := accesscontrol.New(d)
	if err := acSvc.EnsureAppAccessAllowed(externalApp.ClientID, bob.ID, time.Now().UTC()); err != nil {
		t.Fatalf("expected verified managed user to access external app with all_users scope, got: %v", err)
	}
}

func TestManagedAccountActiveOrgRegisterBlockAndOffboardReclaim(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	var adminUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			adminUser = u
			break
		}
	}

	orgA, err := orgSvc.CreateOrganization(adminUser.ID, "Startup Org", "startup-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create orgA: %v", err)
	}
	if _, err := orgSvc.AdminReplaceOrgEmailDomains(orgA.ID, []string{"custommail.org"}, false); err != nil {
		t.Fatalf("verify custommail.org: %v", err)
	}

	member, err := orgSvc.CreateManagedMemberForActor(rbac.SystemActor(), orgA.ID, "employee@custommail.org", "Employee", "OrgSecret123!", "", "", "", nil)
	if err != nil {
		t.Fatalf("create managed member: %v", err)
	}

	cfg := config.Default()
	d := &deps.Deps{Store: st, Cfg: &cfg}
	settingsSvc := settings.New(d)
	authSvc := auth.New(d, audit.New(d), settingsSvc, nil)

	now := time.Now().UTC()
	seedCode := func(id, code string) {
		_ = st.SaveEmailVerificationCode(domain.EmailVerificationCode{
			ID:        id,
			Email:     "employee@custommail.org",
			Purpose:   "register",
			Code:      code,
			ExpiresAt: now.Add(10 * time.Minute),
			CreatedAt: now,
		})
	}

	// 1. Active member in active org MUST BE BLOCKED from self-converting to personal via /api/auth/register.
	seedCode("code_active", "111111")
	if _, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "employee@custommail.org",
		Code:              "111111",
		Password:          "PersonalPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	}); err == nil {
		t.Fatalf("expected active managed member to be blocked from converting to personal account")
	}

	// 2. Org-suspended member STILL belonging to active org MUST ALSO BE BLOCKED from converting via /api/auth/register!
	if _, err := orgSvc.UpdateMemberForActor(rbac.SystemActor(), orgA.ID, member.UserID, domain.OrgMemberSuspended, "", "", nil, nil); err != nil {
		t.Fatalf("suspend member: %v", err)
	}
	seedCode("code_suspended", "222222")
	if _, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "employee@custommail.org",
		Code:              "222222",
		Password:          "PersonalPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	}); err == nil {
		t.Fatalf("expected org-suspended managed member in active org to be blocked from escaping suspension via public register")
	}

	// 3. Remove member from org, then verify platform-freeze STILL blocks self-registration.
	if err := orgSvc.RemoveMemberForActor(rbac.SystemActor(), orgA.ID, member.UserID); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	u, _ := st.GetUser(member.UserID)
	u.Phone = "13800138000"
	u.MFAEnabled = true
	u.MFAMethod = "sms"
	u.Status = domain.UserFrozen
	u.FreezeSource = domain.FreezeSourcePlatform
	_ = st.UpdateUser(u)

	seedCode("code_plat_frozen", "333333")
	if _, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "employee@custommail.org",
		Code:              "333333",
		Password:          "PersonalPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	}); err == nil {
		t.Fatalf("expected platform-frozen managed account to be blocked from self-unfreezing")
	}

	// 4. Once completely removed from org (not platform-frozen, domain not restricted), reclaiming succeeds and wipes MFA/Phone/HomeOrgID.
	u.FreezeSource = domain.FreezeSourceOrg
	_ = st.UpdateUser(u)
	seedCode("code_reclaim", "444444")
	res, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "employee@custommail.org",
		Code:              "444444",
		Password:          "PersonalPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	})
	if err != nil {
		t.Fatalf("expected offboarded non-restricted managed email reclaim to succeed: %v", err)
	}
	upgraded, _ := st.GetUser(res.User.ID)
	if upgraded.AccountType != domain.AccountTypePersonal || upgraded.HomeOrgID != "" || !upgraded.EmailVerified {
		t.Fatalf("unexpected reclaimed account state: %+v", upgraded)
	}
	if upgraded.Phone != "" || upgraded.MFAEnabled || upgraded.MFAMethod != "" {
		t.Fatalf("expected Phone and MFA factors to be wiped on reclaim, got phone=%q mfa=%v", upgraded.Phone, upgraded.MFAEnabled)
	}
}

func TestInvitationRevocationAndAtomicGuard(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	var ownerUser, invitee domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
		} else if u.Role == domain.RoleUser {
			invitee = u
		}
	}

	orgItem, err := orgSvc.CreateOrganization(ownerUser.ID, "Invite Guard Org", "invite-guard", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}

	// Re-inviting the same email must automatically revoke previous pending invitation tokens.
	inv1, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgItem.ID, ownerUser.ID, invitee.Email, "", "")
	if err != nil {
		t.Fatalf("invite 1: %v", err)
	}
	inv2, err := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgItem.ID, ownerUser.ID, invitee.Email, "", "")
	if err != nil {
		t.Fatalf("invite 2: %v", err)
	}
	if _, err := orgSvc.AcceptInvitation(inv1.Token, invitee); err == nil {
		t.Fatalf("expected superseded invitation token inv1 to be revoked and rejected")
	}
	if _, err := orgSvc.AcceptInvitation(inv2.Token, invitee); err != nil {
		t.Fatalf("expected latest invitation token inv2 to succeed: %v", err)
	}
}

func TestOrgAppValidationReReviewAndDepartmentSubtreeDataScope(t *testing.T) {
	st := memory.NewStore()
	rbacSvc := rbac.NewService(st)
	orgSvc := org.NewService(st, rbacSvc)

	var ownerUser, deptAdminUser domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleAdmin {
			ownerUser = u
		} else if u.Role == domain.RoleUser {
			deptAdminUser = u
		}
	}

	orgItem, err := orgSvc.CreateOrganization(ownerUser.ID, "Scoped Org", "scoped-org", "", "", domain.OrgTypeEnterprise)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	if _, err := orgSvc.AdminReplaceOrgEmailDomains(orgItem.ID, []string{"scoped.io"}, false); err != nil {
		t.Fatalf("verify scoped.io: %v", err)
	}

	if _, _, err := orgSvc.CreateOrgApp(
		orgItem.ID,
		ownerUser.ID,
		"Evil JS App",
		"",
		"",
		[]string{"javascript:alert(1)"},
		nil,
		"",
		false,
		[]string{"openid"},
		"org_members",
		nil,
		nil,
	); err == nil {
		t.Fatalf("expected javascript: redirect_uri to be rejected")
	}

	createdApp, _, err := orgSvc.CreateOrgApp(
		orgItem.ID,
		ownerUser.ID,
		"Legit App",
		"",
		"",
		[]string{"https://app.example.com/callback"},
		nil,
		"",
		false,
		[]string{"openid", "profile"},
		"org_members",
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("create legit org app: %v", err)
	}
	createdApp.Status = domain.AppApproved
	_ = st.UpdateApp(createdApp)

	updatedApp, err := orgSvc.UpdateOrgApp(
		orgItem.ID,
		createdApp.ID,
		"Legit App",
		"",
		"",
		[]string{"https://new-host.example.com/callback"},
		nil,
		"",
		false,
		[]string{"openid", "profile"},
		"org_members",
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("update org app: %v", err)
	}
	if updatedApp.Status != domain.AppPending {
		t.Fatalf("expected approved app modifying redirect_uris to reset to pending review, got %s", updatedApp.Status)
	}

	deptEng, _ := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgItem.ID, "", "Engineering", 1)
	deptBackend, _ := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgItem.ID, deptEng.ID, "Backend", 1)
	deptFinance, _ := orgSvc.CreateDepartmentForActor(rbac.SystemActor(), orgItem.ID, "", "Finance", 2)

	inv, _ := orgSvc.InviteMemberForActor(rbac.SystemActor(), orgItem.ID, ownerUser.ID, deptAdminUser.Email, "", deptEng.ID)
	_, _ = orgSvc.AcceptInvitation(inv.Token, deptAdminUser)

	ownerActor := rbacSvc.BuildOrgActor(orgItem, ownerUser.ID)
	deptMgrRole, err := rbacSvc.CreateRole(
		ownerActor,
		domain.RoleScopeOrg,
		orgItem.ID,
		"eng_dept_mgr",
		"Engineering Dept Manager",
		"",
		domain.RoleDataScopeDepartmentAndSub,
		[]string{domain.PermOrgMembersRead, domain.PermOrgMembersWrite, domain.PermOrgDepartmentsRead},
	)
	if err != nil {
		t.Fatalf("create eng_dept_mgr role: %v", err)
	}
	_, _ = rbacSvc.BindRole(ownerActor, domain.RoleScopeOrg, orgItem.ID, domain.RoleSubjectUser, deptAdminUser.ID, deptMgrRole.ID)

	deptMgrActor := rbacSvc.BuildOrgActor(orgItem, deptAdminUser.ID)

	if _, err := orgSvc.CreateManagedMemberForActor(
		deptMgrActor,
		orgItem.ID,
		"dev1@scoped.io",
		"Dev One",
		"Password123!",
		"",
		"",
		"",
		[]string{deptBackend.ID},
	); err != nil {
		t.Fatalf("expected department_and_sub manager to create member in child department Backend, got: %v", err)
	}

	if _, err := orgSvc.CreateManagedMemberForActor(
		deptMgrActor,
		orgItem.ID,
		"fin1@scoped.io",
		"Fin One",
		"Password123!",
		"",
		"",
		"",
		[]string{deptFinance.ID},
	); err == nil {
		t.Fatalf("expected department_and_sub manager to be blocked from creating member in Finance department")
	}

	if err := orgSvc.RemoveMemberForActor(deptMgrActor, orgItem.ID, ownerUser.ID); err == nil {
		t.Fatalf("expected removing primary organization owner to be blocked")
	}
}
