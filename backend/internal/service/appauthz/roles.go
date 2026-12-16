package appauthz

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

type UpsertRoleInput struct {
	ID          string   `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	ResourceIDs []string `json:"resource_ids"`
}

type CreateBindingInput struct {
	RoleID                string                    `json:"role_id"`
	SubjectType           domain.AppRoleSubjectType `json:"subject_type"`
	SubjectID             string                    `json:"subject_id"`
	IncludeSubDepartments *bool                     `json:"include_sub_departments"`
}

func (s *Service) ListRoles(orgID, appID string) ([]domain.AppRole, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return nil, err
	}
	roles, err := s.store.ListAppRoles(app.ID)
	if err != nil {
		return nil, err
	}
	resMap, err := s.store.ListAppRoleResourceMapByApp(app.ID)
	if err != nil {
		return nil, err
	}
	for i := range roles {
		ids := resMap[roles[i].ID]
		if ids == nil {
			ids = []string{}
		}
		roles[i].ResourceIDs = ids
	}
	return roles, nil
}

func (s *Service) UpsertRole(orgID, appID string, input UpsertRoleInput) (domain.AppRole, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return domain.AppRole{}, err
	}
	code := strings.TrimSpace(input.Code)
	if !validCodePattern.MatchString(code) {
		return domain.AppRole{}, fmt.Errorf("role code must be 1-128 chars of letters, digits, ., _, :, /, -")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 128 {
		return domain.AppRole{}, fmt.Errorf("role name is required (max 128 chars)")
	}
	desc := strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(desc) > 500 {
		return domain.AppRole{}, fmt.Errorf("role description too long (max 500 chars)")
	}
	// Pre-validate resource_ids before persisting role to keep operation atomic on invalid input
	if input.ResourceIDs != nil {
		if _, err := s.validateAppResourceIDs(app.ID, input.ResourceIDs); err != nil {
			return domain.AppRole{}, err
		}
	}
	now := time.Now().UTC()
	id := strings.TrimSpace(input.ID)
	var role domain.AppRole
	if id != "" {
		existing, gErr := s.store.GetAppRole(id)
		if gErr != nil || existing.AppID != app.ID {
			return domain.AppRole{}, fmt.Errorf("role not found in this application")
		}
		existing.Code = code
		existing.Name = name
		existing.Description = strings.TrimSpace(input.Description)
		existing.Enabled = input.Enabled
		existing.UpdatedAt = now
		if err := s.store.UpdateAppRole(existing); err != nil {
			return domain.AppRole{}, err
		}
		role = existing
	} else {
		role = domain.AppRole{
			ID:          "arole_" + uuid.NewString(),
			AppID:       app.ID,
			Code:        code,
			Name:        name,
			Description: strings.TrimSpace(input.Description),
			Enabled:     input.Enabled,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := s.store.CreateAppRole(role); err != nil {
			return domain.AppRole{}, err
		}
	}
	if input.ResourceIDs != nil {
		if err := s.replaceRoleResourcesInternal(app.ID, role.ID, input.ResourceIDs, now); err != nil {
			return domain.AppRole{}, err
		}
	}
	resIDs, _ := s.store.ListAppRoleResourceIDs(role.ID)
	if resIDs == nil {
		resIDs = []string{}
	}
	role.ResourceIDs = resIDs
	s.publishAppInvalidation(app.ID)
	return role, nil
}

func (s *Service) ReplaceRoleResources(orgID, appID, roleID string, resourceIDs []string) ([]string, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return nil, err
	}
	role, err := s.store.GetAppRole(roleID)
	if err != nil || role.AppID != app.ID {
		return nil, fmt.Errorf("role not found in this application")
	}
	now := time.Now().UTC()
	if err := s.replaceRoleResourcesInternal(app.ID, role.ID, resourceIDs, now); err != nil {
		return nil, err
	}
	s.publishAppInvalidation(app.ID)
	clean := dedupeNonEmpty(resourceIDs)
	return clean, nil
}

func (s *Service) validateAppResourceIDs(appID string, resourceIDs []string) ([]string, error) {
	clean := dedupeNonEmpty(resourceIDs)
	if len(clean) == 0 {
		return clean, nil
	}
	all, err := s.store.ListAppResources(appID)
	if err != nil {
		return nil, err
	}
	valid := make(map[string]struct{}, len(all))
	for _, r := range all {
		valid[r.ID] = struct{}{}
	}
	for _, rid := range clean {
		if _, ok := valid[rid]; !ok {
			return nil, fmt.Errorf("resource %s does not belong to this application", rid)
		}
	}
	return clean, nil
}

func (s *Service) replaceRoleResourcesInternal(appID, roleID string, resourceIDs []string, now time.Time) error {
	clean, err := s.validateAppResourceIDs(appID, resourceIDs)
	if err != nil {
		return err
	}
	return s.store.ReplaceAppRoleResources(roleID, clean, now)
}

func (s *Service) DeleteRole(orgID, appID, roleID string) error {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteAppRole(app.ID, roleID); err != nil {
		return err
	}
	s.publishAppInvalidation(app.ID)
	return nil
}

func (s *Service) ListRoleBindings(orgID, appID string) ([]domain.AppRoleBinding, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return nil, err
	}
	bindings, err := s.store.ListAppRoleBindings(app.ID)
	if err != nil {
		return nil, err
	}
	roles, _ := s.store.ListAppRoles(app.ID)
	roleMap := make(map[string]domain.AppRole, len(roles))
	for _, r := range roles {
		roleMap[r.ID] = r
	}

	userIDs := make([]string, 0)
	for _, b := range bindings {
		if b.SubjectType == domain.AppRoleSubjectUser {
			userIDs = append(userIDs, b.SubjectID)
		}
	}
	userMap := map[string]domain.User{}
	if len(userIDs) > 0 {
		if fetched, uErr := s.store.GetUsersByIDs(dedupeNonEmpty(userIDs)); uErr == nil {
			userMap = fetched
		}
	}
	groupMap := map[string]domain.OrgGroup{}
	deptMap := map[string]domain.OrgDepartment{}
	if appOrgID := strings.TrimSpace(app.OrgID); appOrgID != "" {
		if groups, gErr := s.store.ListOrgGroupsByOrg(appOrgID); gErr == nil {
			for _, g := range groups {
				groupMap[g.ID] = g
			}
		}
		if depts, dErr := s.store.ListOrgDepartments(appOrgID); dErr == nil {
			for _, d := range depts {
				deptMap[d.ID] = d
			}
		}
	}

	for i := range bindings {
		if r, ok := roleMap[bindings[i].RoleID]; ok {
			bindings[i].RoleCode = r.Code
			bindings[i].RoleName = r.Name
		}
		switch bindings[i].SubjectType {
		case domain.AppRoleSubjectUser:
			if u, ok := userMap[bindings[i].SubjectID]; ok {
				bindings[i].SubjectName = u.DisplayName
				bindings[i].SubjectEmail = u.Email
			}
		case domain.AppRoleSubjectGroup:
			if g, ok := groupMap[bindings[i].SubjectID]; ok {
				bindings[i].SubjectName = g.Name
			}
		case domain.AppRoleSubjectDepartment:
			if d, ok := deptMap[bindings[i].SubjectID]; ok {
				bindings[i].SubjectName = d.Name
			}
		}
	}
	return bindings, nil
}

func (s *Service) CreateRoleBinding(orgID, appID, actorUserID string, input CreateBindingInput) (domain.AppRoleBinding, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return domain.AppRoleBinding{}, err
	}
	roleID := strings.TrimSpace(input.RoleID)
	role, err := s.store.GetAppRole(roleID)
	if err != nil || role.AppID != app.ID {
		return domain.AppRoleBinding{}, fmt.Errorf("role not found in this application")
	}
	subjectType := domain.AppRoleSubjectType(strings.ToLower(strings.TrimSpace(string(input.SubjectType))))
	subjectID := strings.TrimSpace(input.SubjectID)
	if subjectID == "" {
		return domain.AppRoleBinding{}, fmt.Errorf("subject_id is required")
	}
	appOrgID := strings.TrimSpace(app.OrgID)
	includeSub := true
	if input.IncludeSubDepartments != nil {
		includeSub = *input.IncludeSubDepartments
	}

	switch subjectType {
	case domain.AppRoleSubjectUser:
		includeSub = false
		if _, uErr := s.store.GetUser(subjectID); uErr != nil {
			return domain.AppRoleBinding{}, fmt.Errorf("user not found")
		}
		if appOrgID != "" {
			member, mErr := s.store.GetOrgMember(appOrgID, subjectID)
			if mErr != nil || member.Status != domain.OrgMemberActive {
				return domain.AppRoleBinding{}, fmt.Errorf("target user is not an active member of this organization")
			}
		}
	case domain.AppRoleSubjectGroup:
		includeSub = false
		if appOrgID == "" {
			return domain.AppRoleBinding{}, fmt.Errorf("group bindings are only supported for organization applications")
		}
		grp, gErr := s.store.GetOrgGroup(subjectID)
		if gErr != nil || grp.OrgID != appOrgID {
			return domain.AppRoleBinding{}, fmt.Errorf("group not found in this organization")
		}
	case domain.AppRoleSubjectDepartment:
		if appOrgID == "" {
			return domain.AppRoleBinding{}, fmt.Errorf("department bindings are only supported for organization applications")
		}
		dept, dErr := s.store.GetOrgDepartment(subjectID)
		if dErr != nil || dept.OrgID != appOrgID {
			return domain.AppRoleBinding{}, fmt.Errorf("department not found in this organization")
		}
	default:
		return domain.AppRoleBinding{}, fmt.Errorf("unsupported subject_type; must be user, group, or department")
	}

	bindingID := "arb_" + uuid.NewString()
	if existingBindings, lErr := s.store.ListAppRoleBindings(app.ID); lErr == nil {
		for _, eb := range existingBindings {
			if eb.RoleID == role.ID && eb.SubjectType == subjectType && eb.SubjectID == subjectID {
				bindingID = eb.ID
				break
			}
		}
	}
	binding := domain.AppRoleBinding{
		ID:                    bindingID,
		AppID:                 app.ID,
		RoleID:                role.ID,
		RoleCode:              role.Code,
		RoleName:              role.Name,
		SubjectType:           subjectType,
		SubjectID:             subjectID,
		IncludeSubDepartments: includeSub,
		CreatedBy:             strings.TrimSpace(actorUserID),
		CreatedAt:             time.Now().UTC(),
	}
	if err := s.store.CreateAppRoleBinding(binding); err != nil {
		return domain.AppRoleBinding{}, err
	}
	s.publishAppInvalidation(app.ID)
	return binding, nil
}

func (s *Service) DeleteRoleBinding(orgID, appID, bindingID string) error {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteAppRoleBinding(app.ID, bindingID); err != nil {
		return err
	}
	s.publishAppInvalidation(app.ID)
	return nil
}
