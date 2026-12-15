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

func TestDNSTXTEmailDomainOwnershipAndOptionAManagedAccountIsolation(t *testing.T) {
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

	// 1. Creating a managed account BEFORE acme.io is DNS-verified sets EmailVerified=false
	managedMember, err := orgSvc.CreateManagedMember(orgA.ID, "bob@acme.io", "Bob", "Password123!", "E100", "Dev", "", nil)
	if err != nil {
		t.Fatalf("create managed member on unverified domain: %v", err)
	}
	bob, err := st.GetUser(managedMember.UserID)
	if err != nil {
		t.Fatalf("get bob: %v", err)
	}
	if bob.EmailVerified {
		t.Fatalf("expected managed user on unverified domain to start with EmailVerified=false")
	}

	// Set up an internal Org A app and an external Org B app (both approved)
	internalApp, err := st.CreateApp(domain.ClientApp{
		ID:           "app_internal",
		Name:         "Acme Intranet",
		OrgID:        orgA.ID,
		ClientID:     "client_acme_internal",
		RedirectURIs: []string{"https://intranet.acme.io/cb"},
		Scopes:       []string{"openid", "email"},
		Status:       domain.AppApproved,
		AccessScope:  domain.AppAccessScopeOrgMembers,
	})
	if err != nil {
		t.Fatalf("create internal app: %v", err)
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
	acSvc := accesscontrol.New(d, audit.New(d))

	// Option A check: unverified managed account CAN access first-party portal and HomeOrgID internal app,
	// but MUST BE BLOCKED from third-party external app!
	if err := acSvc.EnsureAppAccessAllowed(internalApp.ClientID, bob.ID, time.Now().UTC()); err != nil {
		t.Fatalf("expected unverified managed user to access HomeOrgID internal app, got: %v", err)
	}
	if err := acSvc.EnsureAppAccessAllowed(externalApp.ClientID, bob.ID, time.Now().UTC()); err == nil {
		t.Fatalf("expected unverified managed user to be blocked from external app")
	}

	// 2. Add pending email domain acme.io; rival org cannot block orgA by squatting pending claim, and gets its own distinct token
	claim, err := orgSvc.AddOrgEmailDomain(orgA.ID, "acme.io")
	if err != nil {
		t.Fatalf("add org email domain: %v", err)
	}
	if claim.Status != domain.OrgEmailDomainPending || claim.VerificationToken == "" {
		t.Fatalf("expected pending domain claim with token, got %+v", claim)
	}
	claimB, err := orgSvc.AddOrgEmailDomain(orgB.ID, "acme.io")
	if err != nil {
		t.Fatalf("expected concurrent pending claim by rival org not to DoS-lock domain, got: %v", err)
	}
	if claimB.VerificationToken == claim.VerificationToken {
		t.Fatalf("expected distinct verification tokens across orgs")
	}

	// Mismatched DNS TXT record must fail verification
	orgSvc.SetLookupTXTFunc(func(_ context.Context, host string) ([]string, error) {
		return []string{"mysso-site-verification=wrong-token"}, nil
	})
	if _, _, err := orgSvc.VerifyOrgEmailDomain(orgA.ID, "acme.io"); err == nil {
		t.Fatalf("expected DNS TXT mismatch to fail verification")
	}

	// Matching DNS TXT record verifies domain, purges rival org's pending claim, and marks existing managed member EmailVerified=true!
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
	if _, err := orgSvc.CreateManagedMember(orgB.ID, "hijack@acme.io", "Hijack", "Password123!", "", "", "", nil); err == nil {
		t.Fatalf("expected rival org creating managed account on Org A verified domain to be rejected")
	}

	bobAfterVerify, _ := st.GetUser(bob.ID)
	if !bobAfterVerify.EmailVerified {
		t.Fatalf("expected existing managed user on verified domain to become EmailVerified=true")
	}
	if err := acSvc.EnsureAppAccessAllowed(externalApp.ClientID, bob.ID, time.Now().UTC()); err != nil {
		t.Fatalf("expected verified managed user to access external app with all_users scope, got: %v", err)
	}
}

func TestManagedAccountSafePersonalUpgradeAndPlatformFreezeProtection(t *testing.T) {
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

	// Org A creates a managed account for an unverified external email victim@custommail.org
	member, err := orgSvc.CreateManagedMember(orgA.ID, "victim@custommail.org", "Fake Name", "OrgSecret123!", "", "", "", nil)
	if err != nil {
		t.Fatalf("create managed member: %v", err)
	}
	// Simulate stale MFA / phone / freeze state on the managed account
	u, _ := st.GetUser(member.UserID)
	u.Phone = "13800138000"
	u.MFAEnabled = true
	u.MFAMethod = "sms"
	u.Status = domain.UserFrozen
	u.FreezeSource = "platform"
	_ = st.UpdateUser(u)

	cfg := config.Default()
	d := &deps.Deps{Store: st, Cfg: &cfg}
	settingsSvc := settings.New(d)
	authSvc := auth.New(d, audit.New(d), settingsSvc, nil)

	// Seed a valid registration email verification code (proving real inbox ownership)
	now := time.Now().UTC()
	_ = st.SaveEmailVerificationCode(domain.EmailVerificationCode{
		ID:        "code_1",
		Email:     "victim@custommail.org",
		Purpose:   "register",
		Code:      "123456",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	})

	// 1. Platform-frozen managed account MUST NOT be allowed to self-unfreeze via public registration
	if _, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "victim@custommail.org",
		Code:              "123456",
		Password:          "RealOwnerPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	}); err == nil {
		t.Fatalf("expected platform-frozen managed account upgrade to be blocked")
	}

	// 2. When not platform-frozen (e.g. normal or org-offboarded), real email owner upgrading on non-restricted domain
	// succeeds AND resets Phone, MFA, AccountType, HomeOrgID, and removes unverified org membership!
	u.Status = domain.UserFrozen
	u.FreezeSource = "org"
	_ = st.UpdateUser(u)

	_ = st.SaveEmailVerificationCode(domain.EmailVerificationCode{
		ID:        "code_2",
		Email:     "victim@custommail.org",
		Purpose:   "register",
		Code:      "654321",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	})
	res, err := authSvc.Register(settings.RegisterInput{
		Country:           "CN",
		Email:             "victim@custommail.org",
		Code:              "654321",
		Password:          "RealOwnerPass123!",
		AgreementAccepted: true,
		PrivacyAccepted:   true,
		Role:              domain.RoleUser,
	})
	if err != nil {
		t.Fatalf("expected non-restricted managed account upgrade to succeed for real email owner: %v", err)
	}
	upgraded, _ := st.GetUser(res.User.ID)
	if upgraded.AccountType != domain.AccountTypePersonal || upgraded.HomeOrgID != "" || !upgraded.EmailVerified {
		t.Fatalf("unexpected upgraded account state: %+v", upgraded)
	}
	if upgraded.Phone != "" || upgraded.MFAEnabled || upgraded.MFAMethod != "" {
		t.Fatalf("expected Phone and MFA factors to be wiped on managed-to-personal upgrade, got phone=%q mfa=%v", upgraded.Phone, upgraded.MFAEnabled)
	}
	if _, mErr := st.GetOrgMember(orgA.ID, upgraded.ID); mErr == nil {
		t.Fatalf("expected unverified org membership to be removed upon personal account claim")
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

	// 1. Org OAuth app URL & scope validation + re-review reset on sensitive mutation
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
	)
	if err != nil {
		t.Fatalf("create legit org app: %v", err)
	}
	// Simulate platform admin approval
	createdApp.Status = domain.AppApproved
	_ = st.UpdateApp(createdApp)

	// Changing redirect_uris MUST reset Status from approved back to pending!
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
	)
	if err != nil {
		t.Fatalf("update org app: %v", err)
	}
	if updatedApp.Status != domain.AppPending {
		t.Fatalf("expected approved app modifying redirect_uris to reset to pending review, got %s", updatedApp.Status)
	}

	// 2. RoleDataScope department_and_sub subtree enforcement
	deptEng, _ := orgSvc.CreateDepartment(orgItem.ID, "", "Engineering", 1)
	deptBackend, _ := orgSvc.CreateDepartment(orgItem.ID, deptEng.ID, "Backend", 1)
	deptFinance, _ := orgSvc.CreateDepartment(orgItem.ID, "", "Finance", 2)

	inv, _ := orgSvc.InviteMember(orgItem.ID, ownerUser.ID, deptAdminUser.Email, "", deptEng.ID)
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

	// Allowed: create managed member inside child department Backend (under Engineering subtree)
	if _, err := orgSvc.CreateManagedMemberForActor(
		deptMgrActor,
		orgItem.ID,
		"dev1@scoped.local",
		"Dev One",
		"Password123!",
		"",
		"",
		"",
		[]string{deptBackend.ID},
	); err != nil {
		t.Fatalf("expected department_and_sub manager to create member in child department Backend, got: %v", err)
	}

	// Blocked: create managed member inside sibling department Finance (outside Engineering subtree)
	if _, err := orgSvc.CreateManagedMemberForActor(
		deptMgrActor,
		orgItem.ID,
		"fin1@scoped.local",
		"Fin One",
		"Password123!",
		"",
		"",
		"",
		[]string{deptFinance.ID},
	); err == nil {
		t.Fatalf("expected department_and_sub manager to be blocked from creating member in Finance department")
	}

	// Blocked: remove primary organization owner
	if err := orgSvc.RemoveMemberForActor(deptMgrActor, orgItem.ID, ownerUser.ID); err == nil {
		t.Fatalf("expected removing primary organization owner to be blocked")
	}
}
