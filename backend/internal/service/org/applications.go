package org

import (
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *Service) CanUserCreateOrganization(user domain.User) bool {
	if user.AccountType == domain.AccountTypeManaged {
		return false
	}
	if user.CanCreateOrg {
		return true
	}
	if s.rbac == nil {
		return false
	}
	_, platformPerms := s.rbac.ResolvePlatformRolesAndPermissions(user)
	return hasPlatformOrgWritePermission(platformPerms)
}

func hasPlatformOrgWritePermission(perms []string) bool {
	for _, perm := range perms {
		if perm == domain.PermPlatformWildcard || perm == domain.PermPlatformOrgsWrite {
			return true
		}
	}
	return false
}

func (s *Service) CanUsersCreateOrganization(users []domain.User) map[string]bool {
	out := make(map[string]bool, len(users))
	if len(users) == 0 {
		return out
	}
	needRBAC := make([]string, 0, len(users))
	for _, u := range users {
		if u.AccountType == domain.AccountTypeManaged {
			out[u.ID] = false
			continue
		}
		if u.CanCreateOrg {
			out[u.ID] = true
			continue
		}
		needRBAC = append(needRBAC, u.ID)
	}
	if len(needRBAC) == 0 {
		return out
	}
	roles, rErr := s.store.ListRoles(domain.RoleScopePlatform, "")
	bindings, bErr := s.store.ListRoleBindingsBySubjects(domain.RoleScopePlatform, "", domain.RoleSubjectUser, needRBAC)
	if rErr != nil || bErr != nil {
		return out
	}
	grantingRoleIDs := make(map[string]struct{})
	for _, r := range roles {
		if hasPlatformOrgWritePermission(r.Permissions) {
			grantingRoleIDs[r.ID] = struct{}{}
		}
	}
	for _, b := range bindings {
		if _, ok := grantingRoleIDs[b.RoleID]; ok {
			out[b.SubjectID] = true
		}
	}
	allBindings, allErr := s.store.ListRoleBindings(domain.RoleScopePlatform, "")
	if allErr == nil && len(allBindings) == 0 {
		for _, u := range users {
			if u.AccountType == domain.AccountTypeManaged || out[u.ID] {
				continue
			}
			if u.Role == domain.RoleAdmin {
				out[u.ID] = true
			}
		}
	}
	return out
}

func (s *Service) SubmitOrgCreationApplication(
	user domain.User,
	orgName, entityType, contactName, contactInfo, purpose, materialNote string,
	attachments []domain.OrgCreationAttachment,
) (domain.OrgCreationApplication, error) {
	latestUser, err := s.store.GetUser(user.ID)
	if err != nil {
		return domain.OrgCreationApplication{}, err
	}
	user = latestUser
	if user.AccountType == domain.AccountTypeManaged {
		return domain.OrgCreationApplication{}, fmt.Errorf("managed accounts cannot self-create organizations")
	}
	if s.CanUserCreateOrganization(user) {
		return domain.OrgCreationApplication{}, fmt.Errorf("organization creation permission already granted")
	}
	if user.OrgCreationApplication != nil && user.OrgCreationApplication.Status == "pending" {
		return domain.OrgCreationApplication{}, fmt.Errorf("organization creation application is already pending review")
	}
	orgName = strings.TrimSpace(orgName)
	entityType = strings.TrimSpace(entityType)
	contactName = strings.TrimSpace(contactName)
	contactInfo = strings.TrimSpace(contactInfo)
	purpose = strings.TrimSpace(purpose)
	materialNote = strings.TrimSpace(materialNote)

	if orgName == "" {
		return domain.OrgCreationApplication{}, fmt.Errorf("organization name is required")
	}
	if entityType == "" {
		entityType = "company"
	}
	if contactName == "" || contactInfo == "" {
		return domain.OrgCreationApplication{}, fmt.Errorf("contact name and contact info are required")
	}
	if purpose == "" || (materialNote == "" && len(attachments) == 0) {
		return domain.OrgCreationApplication{}, fmt.Errorf("application purpose and supporting materials are required")
	}
	if len(attachments) > 3 {
		return domain.OrgCreationApplication{}, fmt.Errorf("at most 3 attachments are allowed")
	}

	app := domain.OrgCreationApplication{
		Status:       "pending",
		OrgName:      orgName,
		EntityType:   entityType,
		ContactName:  contactName,
		ContactInfo:  contactInfo,
		Purpose:      purpose,
		MaterialNote: materialNote,
		Attachments:  attachments,
		SubmittedAt:  time.Now().UTC(),
	}
	user.OrgCreationApplication = &app
	if err := s.store.UpdateUserOrgCreationApplication(user.ID, user.CanCreateOrg, &app); err != nil {
		return domain.OrgCreationApplication{}, err
	}
	return app, nil
}

func (s *Service) ListOrgCreationApplications(statusFilter string) ([]domain.User, error) {
	return s.store.ListOrgCreationApplications(statusFilter)
}

func (s *Service) ReviewOrgCreationApplication(reviewerID, targetUserID, decision, comment string) (domain.User, error) {
	user, err := s.store.GetUser(targetUserID)
	if err != nil {
		return domain.User{}, fmt.Errorf("user not found")
	}
	if user.OrgCreationApplication == nil {
		return domain.User{}, fmt.Errorf("organization creation application not found")
	}
	decision = strings.ToLower(strings.TrimSpace(decision))
	comment = strings.TrimSpace(comment)
	now := time.Now().UTC()

	app := *user.OrgCreationApplication
	switch decision {
	case "approve":
		app.Status = "approved"
		app.ReviewedAt = &now
		app.ReviewerID = reviewerID
		app.ReviewComment = comment
		user.CanCreateOrg = true
	case "reject":
		if comment == "" {
			return domain.User{}, fmt.Errorf("rejection reason is required")
		}
		app.Status = "rejected"
		app.ReviewedAt = &now
		app.ReviewerID = reviewerID
		app.ReviewComment = comment
	default:
		return domain.User{}, fmt.Errorf("invalid review decision")
	}
	user.OrgCreationApplication = &app
	if err := s.store.UpdateUserOrgCreationApplication(user.ID, user.CanCreateOrg, &app); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (s *Service) DeleteOrgCreationApplication(targetUserID string) ([]domain.OrgCreationAttachment, error) {
	user, err := s.store.GetUser(targetUserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if user.OrgCreationApplication == nil {
		return nil, fmt.Errorf("organization creation application not found")
	}
	attachments := append([]domain.OrgCreationAttachment(nil), user.OrgCreationApplication.Attachments...)
	user.OrgCreationApplication = nil
	if err := s.store.UpdateUserOrgCreationApplication(user.ID, user.CanCreateOrg, nil); err != nil {
		return nil, err
	}
	return attachments, nil
}
