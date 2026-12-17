package memory

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) UpdateSessionActiveOrg(token, activeOrgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[token]
	if !ok {
		return ErrNotFound
	}
	sess.ActiveOrgID = strings.TrimSpace(activeOrgID)
	s.sessions[token] = sess
	return nil
}

func (s *MemoryStore) UpdateSessionACR(token, acr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[token]
	if !ok {
		return ErrNotFound
	}
	sess.ACR = strings.TrimSpace(acr)
	s.sessions[token] = sess
	return nil
}

func (s *MemoryStore) ListAppsByOrg(orgID string) []domain.ClientApp {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.ClientApp{}
	for _, app := range s.apps {
		if app.OrgID == orgID {
			items = append(items, app)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (s *MemoryStore) ListOrgGroupsByOrg(orgID string) ([]domain.OrgGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.OrgGroup{}
	for _, g := range s.developerGroups {
		if g.OrgID == orgID {
			items = append(items, g)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) ListUserGroupsByOrg(orgID, userID string) ([]domain.OrgGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.OrgGroup{}
	for _, g := range s.developerGroups {
		if g.OrgID != orgID {
			continue
		}
		if members, ok := s.developerGroupMembers[g.ID]; ok {
			if _, exists := members[userID]; exists {
				items = append(items, g)
			}
		}
	}
	return items, nil
}

func (s *MemoryStore) ListOrgAccessLogsByOrgPaginated(orgID string, includeDeleted bool, page, pageSize int, filters ...string) ([]domain.OrgAccessLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	kw := ""
	if len(filters) > 0 {
		kw = strings.ToLower(strings.TrimSpace(filters[0]))
	}
	targetType := ""
	if len(filters) > 1 {
		targetType = strings.ToLower(strings.TrimSpace(filters[1]))
		if targetType == "all" {
			targetType = ""
		}
	}
	filtered := []domain.OrgAccessLog{}
	for _, l := range s.developerAccessLogs {
		if l.OrgID != orgID {
			continue
		}
		if !includeDeleted && l.DeletedAt != nil {
			continue
		}
		if targetType == "delegated_app" {
			if strings.ToLower(l.TargetType) != "app" && strings.TrimSpace(l.AppID) == "" {
				continue
			}
		} else if targetType != "" && strings.ToLower(l.TargetType) != targetType {
			continue
		}
		if kw != "" {
			actorEmail := ""
			actorName := ""
			if u, exists := s.users[l.ActorID]; exists {
				actorEmail = strings.ToLower(u.Email)
				actorName = strings.ToLower(u.DisplayName)
			}
			if !strings.Contains(strings.ToLower(l.Action), kw) &&
				!strings.Contains(strings.ToLower(l.TargetType), kw) &&
				!strings.Contains(strings.ToLower(l.TargetID), kw) &&
				!strings.Contains(actorEmail, kw) &&
				!strings.Contains(actorName, kw) {
				continue
			}
		}
		filtered = append(filtered, l)
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgAccessLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

func (s *MemoryStore) CreateOrganization(org domain.Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	slug := strings.ToLower(strings.TrimSpace(org.Slug))
	for _, existing := range s.organizations {
		if existing.Slug == slug {
			return fmt.Errorf("organization slug already exists")
		}
	}
	org.Slug = slug
	if org.OrgType == "" {
		org.OrgType = domain.OrgTypeEnterprise
	}
	if org.Status == "" {
		org.Status = domain.OrgStatusActive
	}
	s.organizations[org.ID] = org
	return nil
}

func (s *MemoryStore) GetOrganization(id string) (domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	org, ok := s.organizations[id]
	if !ok {
		return domain.Organization{}, ErrNotFound
	}
	return org, nil
}

func (s *MemoryStore) GetOrganizationsByIDs(ids []string) (map[string]domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]domain.Organization, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if org, ok := s.organizations[id]; ok {
			out[id] = org
		}
	}
	return out, nil
}

func (s *MemoryStore) FindOrganizationBySlug(slug string) (domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := strings.ToLower(strings.TrimSpace(slug))
	for _, org := range s.organizations {
		if org.Slug == target {
			return org, nil
		}
	}
	return domain.Organization{}, ErrNotFound
}

func (s *MemoryStore) ListOrganizations(page, pageSize int, keyword, statusFilter string) ([]domain.Organization, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	st := strings.TrimSpace(statusFilter)
	items := []domain.Organization{}
	for _, org := range s.organizations {
		if kw != "" && !strings.Contains(strings.ToLower(org.Name), kw) && !strings.Contains(strings.ToLower(org.Slug), kw) {
			continue
		}
		if st != "" && st != "all" && string(org.Status) != st {
			continue
		}
		items = append(items, org)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.Organization{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func (s *MemoryStore) ListOrganizationsByUser(userID string) ([]domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Organization{}
	for _, m := range s.orgMembers {
		if m.UserID != userID || m.Status != domain.OrgMemberActive {
			continue
		}
		if org, ok := s.organizations[m.OrgID]; ok && org.Status == domain.OrgStatusActive {
			items = append(items, org)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) ListAllOrganizationsByUser(userID string) ([]domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Organization{}
	seen := map[string]struct{}{}
	for _, org := range s.organizations {
		if org.OwnerUserID == userID {
			items = append(items, org)
			seen[org.ID] = struct{}{}
		}
	}
	for _, m := range s.orgMembers {
		if m.UserID != userID {
			continue
		}
		if _, ok := seen[m.OrgID]; ok {
			continue
		}
		if org, ok := s.organizations[m.OrgID]; ok {
			items = append(items, org)
			seen[org.ID] = struct{}{}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) UpdateOrganization(org domain.Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.organizations[org.ID]; !ok {
		return ErrNotFound
	}
	org.Slug = strings.ToLower(strings.TrimSpace(org.Slug))
	for id, existing := range s.organizations {
		if id != org.ID && existing.Slug == org.Slug {
			return fmt.Errorf("organization slug already exists")
		}
	}
	s.organizations[org.ID] = org
	return nil
}

func (s *MemoryStore) ListOrganizationsScheduledForDeletion(before time.Time) ([]domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Organization{}
	for _, org := range s.organizations {
		if org.DeletionScheduledAt != nil && !org.DeletionScheduledAt.After(before) {
			items = append(items, org)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].DeletionScheduledAt.Before(*items[j].DeletionScheduledAt)
	})
	return items, nil
}

func (s *MemoryStore) DeleteOrganization(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("organization id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.organizations[id]; !ok {
		return ErrNotFound
	}
	delete(s.organizations, id)
	for domKey, dom := range s.orgEmailDomains {
		if dom.OrgID == id {
			delete(s.orgEmailDomains, domKey)
		}
	}
	for codeKey, code := range s.authCodes {
		if code.OrgID == id {
			delete(s.authCodes, codeKey)
		}
	}
	for rtKey, rt := range s.refreshTokens {
		if rt.OrgID == id {
			delete(s.refreshTokens, rtKey)
		}
	}
	for k, g := range s.developerGroups {
		if g.OrgID == id {
			delete(s.developerGroups, k)
			delete(s.developerGroupMembers, k)
			for appID, bindings := range s.appGroupBindings {
				delete(bindings, k)
				if len(bindings) == 0 {
					delete(s.appGroupBindings, appID)
				}
			}
			for bk, b := range s.appRoleBindings {
				if b.SubjectType == domain.AppRoleSubjectGroup && b.SubjectID == k {
					delete(s.appRoleBindings, bk)
				}
			}
		}
	}
	for appID, app := range s.apps {
		if app.OrgID == id {
			s.deleteAppCascadeLocked(appID, app.ClientID)
		}
	}
	now := time.Now().UTC()
	for uid, u := range s.users {
		if u.HomeOrgID != id {
			continue
		}
		if u.AccountType == domain.AccountTypeManaged {
			u.Status = domain.UserFrozen
			u.FreezeSource = domain.FreezeSourceOrg
			u.FreezeReason = "Organization deleted"
			u.AuthVersion++
			s.users[uid] = u
			for tok, sess := range s.sessions {
				if sess.UserID == uid {
					delete(s.sessions, tok)
				}
			}
			for rtKey, rt := range s.refreshTokens {
				if rt.UserID == uid && !rt.Revoked {
					rt.Revoked = true
					rt.RevokedAt = &now
					s.refreshTokens[rtKey] = rt
				}
			}
			for chTok, ch := range s.authChallenges {
				if ch.UserID == uid {
					delete(s.authChallenges, chTok)
				}
			}
			for pkID, pk := range s.passkeys {
				if pk.UserID == uid {
					delete(s.passkeys, pkID)
				}
			}
		} else {
			u.HomeOrgID = ""
			s.users[uid] = u
		}
	}
	for resID, res := range s.apiResources {
		if res.OrgID == id {
			delete(s.apiResources, resID)
		}
	}
	for dk, d := range s.orgDelegations {
		if d.OrgID == id {
			delete(s.orgDelegations, dk)
		}
	}
	filteredAccessLogs := s.developerAccessLogs[:0]
	for _, logItem := range s.developerAccessLogs {
		if logItem.OrgID != id {
			filteredAccessLogs = append(filteredAccessLogs, logItem)
		}
	}
	s.developerAccessLogs = filteredAccessLogs
	for k, p := range s.policies {
		if p.OrgID == id {
			delete(s.policies, k)
		}
	}
	delete(s.settings, "org_gateway_default_deny:"+id)
	delete(s.settings, "org_gateway_shared_secret:"+id)
	delete(s.settings, "org_gateway_proxy_mode:"+id)
	for k, m := range s.orgMembers {
		if m.OrgID == id {
			delete(s.orgMembers, k)
		}
	}
	for k, inv := range s.orgInvitations {
		if inv.OrgID == id {
			delete(s.orgInvitations, k)
		}
	}
	for k, d := range s.orgDepartments {
		if d.OrgID == id {
			delete(s.orgDepartments, k)
		}
	}
	for k, links := range s.orgMemberDepartments {
		kept := links[:0]
		for _, link := range links {
			if link.OrgID != id {
				kept = append(kept, link)
			}
		}
		if len(kept) == 0 {
			delete(s.orgMemberDepartments, k)
		} else {
			s.orgMemberDepartments[k] = kept
		}
	}
	for k, r := range s.roles {
		if r.Scope == domain.RoleScopeOrg && r.OrgID == id {
			delete(s.roles, k)
		}
	}
	for k, b := range s.roleBindings {
		if b.Scope == domain.RoleScopeOrg && b.OrgID == id {
			delete(s.roleBindings, k)
		}
	}
	for tok, sess := range s.sessions {
		if sess.ActiveOrgID == id {
			sess.ActiveOrgID = ""
			s.sessions[tok] = sess
		}
	}
	return nil
}

func orgMemberKey(orgID, userID string) string {
	return orgID + "::" + userID
}

func (s *MemoryStore) UpsertOrgMember(member domain.OrgMember) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if member.Status == "" {
		member.Status = domain.OrgMemberActive
	}
	s.orgMembers[orgMemberKey(member.OrgID, member.UserID)] = member
	return nil
}

func (s *MemoryStore) GetOrgMember(orgID, userID string) (domain.OrgMember, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.orgMembers[orgMemberKey(orgID, userID)]
	if !ok {
		return domain.OrgMember{}, ErrNotFound
	}
	if u, exists := s.users[userID]; exists {
		m.Email = u.Email
		m.Phone = u.Phone
		m.DisplayName = u.DisplayName
		m.AccountType = u.AccountType
		m.UserStatus = u.Status
	}
	return m, nil
}

func (s *MemoryStore) ListOrgMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	st := strings.TrimSpace(statusFilter)
	acctFilter := ""
	if len(accountTypeFilter) > 0 {
		switch strings.ToLower(strings.TrimSpace(accountTypeFilter[0])) {
		case string(domain.AccountTypeManaged):
			acctFilter = string(domain.AccountTypeManaged)
		case string(domain.AccountTypePersonal):
			acctFilter = string(domain.AccountTypePersonal)
		}
	}
	deptPrefix := ""
	if departmentID != "" {
		if dept, ok := s.orgDepartments[departmentID]; ok {
			deptPrefix = dept.Path
		}
	}
	items := []domain.OrgMember{}
	for _, m := range s.orgMembers {
		if m.OrgID != orgID {
			continue
		}
		if st != "" && st != "all" && string(m.Status) != st {
			continue
		}
		if u, exists := s.users[m.UserID]; exists {
			m.Email = u.Email
			m.Phone = u.Phone
			m.DisplayName = u.DisplayName
			m.AccountType = u.AccountType
			m.UserStatus = u.Status
		}
		effAcct := string(m.AccountType)
		if effAcct == "" {
			effAcct = string(domain.AccountTypePersonal)
		}
		if acctFilter != "" && effAcct != acctFilter {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(m.Email), kw) && !strings.Contains(strings.ToLower(m.DisplayName), kw) && !strings.Contains(strings.ToLower(m.EmployeeNo), kw) {
			continue
		}
		if departmentID != "" {
			matched := false
			for _, md := range s.orgMemberDepartments[orgMemberKey(orgID, m.UserID)] {
				if md.DepartmentID == departmentID {
					matched = true
					break
				}
				if deptPrefix != "" {
					if d, ok := s.orgDepartments[md.DepartmentID]; ok && strings.HasPrefix(d.Path, deptPrefix+"/") {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		items = append(items, m)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].JoinedAt.After(items[j].JoinedAt)
	})
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgMember{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func (s *MemoryStore) DeleteOrgMember(orgID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := orgMemberKey(orgID, userID)
	if _, ok := s.orgMembers[k]; !ok {
		return ErrNotFound
	}
	delete(s.orgMembers, k)
	delete(s.orgMemberDepartments, k)
	for bk, b := range s.roleBindings {
		if b.Scope == domain.RoleScopeOrg && b.OrgID == orgID && b.SubjectType == domain.RoleSubjectUser && b.SubjectID == userID {
			delete(s.roleBindings, bk)
		}
	}
	for gid, g := range s.developerGroups {
		if g.OrgID == orgID {
			if members, exists := s.developerGroupMembers[gid]; exists {
				delete(members, userID)
			}
		}
	}
	return nil
}

func (s *MemoryStore) CreateOrgInvitation(inv domain.OrgInvitation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if inv.Status == "" {
		inv.Status = domain.OrgInvitationPending
	}
	inv.Email = strings.ToLower(strings.TrimSpace(inv.Email))
	s.orgInvitations[inv.Token] = inv
	return nil
}

func (s *MemoryStore) GetOrgInvitationByToken(token string) (domain.OrgInvitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.orgInvitations[token]
	if !ok {
		return domain.OrgInvitation{}, ErrNotFound
	}
	if org, exists := s.organizations[inv.OrgID]; exists {
		inv.OrgName = org.Name
		inv.OrgSlug = org.Slug
		inv.OrgLogoURL = org.LogoURL
	}
	return inv, nil
}

func (s *MemoryStore) listOrgInvitationsByOrg(orgID string) ([]domain.OrgInvitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.OrgInvitation{}
	for _, inv := range s.orgInvitations {
		if inv.OrgID == orgID {
			items = append(items, inv)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) ListPendingOrgInvitationsByEmail(email string) ([]domain.OrgInvitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := strings.ToLower(strings.TrimSpace(email))
	now := time.Now().UTC()
	items := []domain.OrgInvitation{}
	for _, inv := range s.orgInvitations {
		if inv.Email == target && inv.Status == domain.OrgInvitationPending && inv.ExpiresAt.After(now) {
			if org, ok := s.organizations[inv.OrgID]; ok && org.Status == domain.OrgStatusActive {
				inv.OrgName = org.Name
				inv.OrgSlug = org.Slug
				inv.OrgLogoURL = org.LogoURL
				items = append(items, inv)
			}
		}
	}
	return items, nil
}

func (s *MemoryStore) GetOrgInvitationByID(id string) (domain.OrgInvitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := strings.TrimSpace(id)
	for _, inv := range s.orgInvitations {
		if inv.ID == target {
			if org, exists := s.organizations[inv.OrgID]; exists {
				inv.OrgName = org.Name
				inv.OrgSlug = org.Slug
				inv.OrgLogoURL = org.LogoURL
			}
			return inv, nil
		}
	}
	return domain.OrgInvitation{}, ErrNotFound
}

func (s *MemoryStore) UpdateOrgInvitationStatus(id string, status domain.OrgInvitationStatus, acceptedAt *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, inv := range s.orgInvitations {
		if inv.ID == id {
			if inv.Status != domain.OrgInvitationPending {
				return ErrNotFound
			}
			inv.Status = status
			inv.AcceptedAt = acceptedAt
			s.orgInvitations[k] = inv
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) RevokePendingOrgInvitationsByOrg(orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, inv := range s.orgInvitations {
		if inv.OrgID == orgID && inv.Status == domain.OrgInvitationPending {
			inv.Status = domain.OrgInvitationRevoked
			s.orgInvitations[k] = inv
		}
	}
	return nil
}

func (s *MemoryStore) RevokePendingOrgInvitationsByEmail(orgID, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalized := strings.ToLower(strings.TrimSpace(email))
	if strings.TrimSpace(orgID) == "" || normalized == "" {
		return nil
	}
	for k, inv := range s.orgInvitations {
		if inv.OrgID == orgID && inv.Status == domain.OrgInvitationPending && strings.EqualFold(inv.Email, normalized) {
			inv.Status = domain.OrgInvitationRevoked
			s.orgInvitations[k] = inv
		}
	}
	return nil
}

func (s *MemoryStore) AcceptOrgInvitationAtomic(invitationID, orgID, expectedEmail string, member domain.OrgMember, binding *domain.RoleBinding, departmentID string, acceptedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgItem, orgExists := s.organizations[strings.TrimSpace(orgID)]
	if !orgExists || orgItem.Status != domain.OrgStatusActive || orgItem.DeletionScheduledAt != nil {
		return fmt.Errorf("organization is not active")
	}

	mKey := orgMemberKey(member.OrgID, member.UserID)
	if _, exists := s.orgMembers[mKey]; exists {
		return fmt.Errorf("user is already a member of this organization")
	}

	var invKey string
	var inv domain.OrgInvitation
	found := false
	for k, item := range s.orgInvitations {
		if item.ID == invitationID {
			invKey = k
			inv = item
			found = true
			break
		}
	}
	if !found || inv.OrgID != strings.TrimSpace(orgID) || inv.Status != domain.OrgInvitationPending || inv.ExpiresAt.Before(acceptedAt) {
		return ErrNotFound
	}
	if expected := strings.ToLower(strings.TrimSpace(expectedEmail)); expected != "" && !strings.EqualFold(inv.Email, expected) {
		return ErrNotFound
	}
	inv.Status = domain.OrgInvitationAccepted
	inv.AcceptedAt = &acceptedAt
	s.orgInvitations[invKey] = inv

	for k, item := range s.orgInvitations {
		if k != invKey && item.OrgID == inv.OrgID && item.Status == domain.OrgInvitationPending && strings.EqualFold(item.Email, inv.Email) {
			item.Status = domain.OrgInvitationRevoked
			s.orgInvitations[k] = item
		}
	}

	if member.Status == "" {
		member.Status = domain.OrgMemberActive
	}
	s.orgMembers[mKey] = member

	if binding != nil && strings.TrimSpace(binding.RoleID) != "" {
		if r, ok := s.roles[binding.RoleID]; ok && r.Scope == domain.RoleScopeOrg && r.OrgID == member.OrgID {
			dup := false
			for _, existing := range s.roleBindings {
				if existing.Scope == binding.Scope && existing.OrgID == binding.OrgID && existing.SubjectType == binding.SubjectType && existing.SubjectID == binding.SubjectID && existing.RoleID == binding.RoleID {
					dup = true
					break
				}
			}
			if !dup {
				s.roleBindings[binding.ID] = *binding
			}
		}
	}

	if deptID := strings.TrimSpace(departmentID); deptID != "" {
		if dept, ok := s.orgDepartments[deptID]; ok && dept.OrgID == member.OrgID {
			s.orgMemberDepartments[mKey] = []domain.OrgMemberDepartment{{
				OrgID:        member.OrgID,
				UserID:       member.UserID,
				DepartmentID: deptID,
				IsPrimary:    true,
				CreatedAt:    acceptedAt,
			}}
		}
	}
	return nil
}

func (s *MemoryStore) DeleteOrgInvitation(orgID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, inv := range s.orgInvitations {
		if inv.OrgID == orgID && inv.ID == id {
			delete(s.orgInvitations, k)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) ListOrgInvitationsByOrgPaged(orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	return s.ListOrgInvitationsByOrgScopedPaged(orgID, nil, page, pageSize)
}

func (s *MemoryStore) ListOrgInvitationsByOrgScopedPaged(orgID string, allowedDeptIDs []string, page, pageSize int) ([]domain.OrgInvitation, int, error) {
	all, err := s.listOrgInvitationsByOrg(orgID)
	if err != nil {
		return nil, 0, err
	}
	if allowedDeptIDs != nil {
		allowedSet := make(map[string]struct{}, len(allowedDeptIDs))
		for _, d := range allowedDeptIDs {
			allowedSet[d] = struct{}{}
		}
		filtered := make([]domain.OrgInvitation, 0, len(all))
		for _, inv := range all {
			if _, ok := allowedSet[inv.DepartmentID]; ok {
				filtered = append(filtered, inv)
			}
		}
		all = filtered
	}
	total := len(all)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgInvitation{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *MemoryStore) BatchDeleteOrgInvitations(orgID string, ids []string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	var deleted int64
	for k, inv := range s.orgInvitations {
		if inv.OrgID == orgID {
			if _, ok := idSet[inv.ID]; ok {
				delete(s.orgInvitations, k)
				deleted++
			}
		}
	}
	return deleted, nil
}

func (s *MemoryStore) CreateOrgDepartment(dept domain.OrgDepartment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	actualPath := "/" + strings.TrimSpace(dept.ID)
	if parentID := strings.TrimSpace(dept.ParentID); parentID != "" {
		parent, exists := s.orgDepartments[parentID]
		if !exists || parent.OrgID != dept.OrgID {
			return fmt.Errorf("parent department not found")
		}
		actualPath = parent.Path + "/" + strings.TrimSpace(dept.ID)
	}
	trimmed := strings.Trim(actualPath, "/")
	if trimmed != "" && strings.Count(trimmed, "/")+1 > 16 {
		return fmt.Errorf("department hierarchy cannot exceed 16 levels")
	}
	dept.Path = actualPath
	s.orgDepartments[dept.ID] = dept
	return nil
}

func (s *MemoryStore) GetOrgDepartment(id string) (domain.OrgDepartment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.orgDepartments[id]
	if !ok {
		return domain.OrgDepartment{}, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) ListOrgDepartments(orgID string) ([]domain.OrgDepartment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.OrgDepartment{}
	for _, d := range s.orgDepartments {
		if d.OrgID == orgID {
			items = append(items, d)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SortOrder != items[j].SortOrder {
			return items[i].SortOrder < items[j].SortOrder
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) UpdateOrgDepartment(dept domain.OrgDepartment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orgDepartments[dept.ID]; !ok {
		return ErrNotFound
	}
	s.orgDepartments[dept.ID] = dept
	return nil
}

func (s *MemoryStore) MoveOrgDepartmentAtomic(dept domain.OrgDepartment, _, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.orgDepartments[dept.ID]
	if !ok || current.OrgID != dept.OrgID {
		return ErrNotFound
	}
	actualOldPrefix := current.Path
	if actualOldPrefix == "" {
		actualOldPrefix = "/" + dept.ID
	}
	actualNewPrefix := "/" + dept.ID
	if newParentID := strings.TrimSpace(dept.ParentID); newParentID != "" {
		parent, exists := s.orgDepartments[newParentID]
		if !exists || parent.OrgID != dept.OrgID {
			return ErrNotFound
		}
		if parent.ID == dept.ID || parent.Path == actualOldPrefix || strings.HasPrefix(parent.Path, actualOldPrefix+"/") {
			return fmt.Errorf("cannot move department into its own subtree")
		}
		actualNewPrefix = parent.Path + "/" + dept.ID
	}
	if trimmed := strings.Trim(actualNewPrefix, "/"); trimmed != "" && strings.Count(trimmed, "/")+1 > 16 {
		return fmt.Errorf("department hierarchy cannot exceed 16 levels")
	}
	dept.Path = actualNewPrefix
	if actualOldPrefix != actualNewPrefix {
		for id, d := range s.orgDepartments {
			if d.OrgID == dept.OrgID && id != dept.ID && strings.HasPrefix(d.Path, actualOldPrefix+"/") {
				cand := actualNewPrefix + strings.TrimPrefix(d.Path, actualOldPrefix)
				if trimmed := strings.Trim(cand, "/"); trimmed != "" && strings.Count(trimmed, "/")+1 > 16 {
					return fmt.Errorf("department hierarchy cannot exceed 16 levels")
				}
			}
		}
	}
	s.orgDepartments[dept.ID] = dept
	if actualOldPrefix != "" && actualNewPrefix != "" && actualOldPrefix != actualNewPrefix {
		for id, d := range s.orgDepartments {
			if d.OrgID != dept.OrgID || id == dept.ID {
				continue
			}
			if d.Path == actualOldPrefix || strings.HasPrefix(d.Path, actualOldPrefix+"/") {
				d.Path = actualNewPrefix + strings.TrimPrefix(d.Path, actualOldPrefix)
				d.UpdatedAt = dept.UpdatedAt
				s.orgDepartments[id] = d
			}
		}
	}
	return nil
}

func (s *MemoryStore) DeleteOrgDepartment(orgID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.orgDepartments[id]
	if !ok || d.OrgID != orgID {
		return ErrNotFound
	}
	for _, item := range s.orgDepartments {
		if item.OrgID == orgID && item.ParentID == id {
			return fmt.Errorf("cannot delete department that still has child departments")
		}
	}
	delete(s.orgDepartments, id)
	for k, list := range s.orgMemberDepartments {
		filtered := make([]domain.OrgMemberDepartment, 0, len(list))
		for _, md := range list {
			if md.DepartmentID != id {
				filtered = append(filtered, md)
			}
		}
		s.orgMemberDepartments[k] = filtered
	}
	for bk, b := range s.roleBindings {
		if b.Scope == domain.RoleScopeOrg && b.OrgID == orgID && b.SubjectType == domain.RoleSubjectDepartment && b.SubjectID == id {
			delete(s.roleBindings, bk)
		}
	}
	for invKey, inv := range s.orgInvitations {
		if inv.OrgID == orgID && inv.DepartmentID == id && inv.Status == domain.OrgInvitationPending {
			inv.DepartmentID = ""
			s.orgInvitations[invKey] = inv
		}
	}
	return nil
}

func (s *MemoryStore) ReplaceOrgMemberDepartments(orgID, userID string, departmentIDs []string, primaryDeptID string, createdAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]domain.OrgMemberDepartment, 0, len(departmentIDs))
	seen := map[string]struct{}{}
	cleanIDs := make([]string, 0, len(departmentIDs))
	for _, deptID := range departmentIDs {
		deptID = strings.TrimSpace(deptID)
		if deptID == "" {
			continue
		}
		if _, ok := seen[deptID]; ok {
			continue
		}
		d, exists := s.orgDepartments[deptID]
		if !exists || d.OrgID != orgID {
			return fmt.Errorf("department does not belong to organization")
		}
		seen[deptID] = struct{}{}
		cleanIDs = append(cleanIDs, deptID)
	}
	primaryDeptID = strings.TrimSpace(primaryDeptID)
	if primaryDeptID != "" {
		if _, ok := seen[primaryDeptID]; !ok {
			primaryDeptID = ""
		}
	}
	for i, deptID := range cleanIDs {
		list = append(list, domain.OrgMemberDepartment{
			OrgID:        orgID,
			UserID:       userID,
			DepartmentID: deptID,
			IsPrimary:    deptID == primaryDeptID || (primaryDeptID == "" && i == 0),
			CreatedAt:    createdAt,
		})
	}
	s.orgMemberDepartments[orgMemberKey(orgID, userID)] = list
	return nil
}

func (s *MemoryStore) ListOrgMemberDepartments(orgID, userID string) ([]domain.OrgMemberDepartment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.orgMemberDepartments[orgMemberKey(orgID, userID)]
	out := make([]domain.OrgMemberDepartment, len(list))
	copy(out, list)
	return out, nil
}

func (s *MemoryStore) ListOrgMemberDepartmentsByUsers(orgID string, userIDs []string) (map[string][]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]string, len(userIDs))
	for _, uid := range userIDs {
		for _, md := range s.orgMemberDepartments[orgMemberKey(orgID, uid)] {
			out[uid] = append(out[uid], md.DepartmentID)
		}
	}
	return out, nil
}

func (s *MemoryStore) ListOrgMembersByAllowedDepartments(orgID string, allowedDepartmentIDs []string, includeSelfUserID string, page, pageSize int, keyword, statusFilter string, accountTypeFilter ...string) ([]domain.OrgMember, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	allowedSet := make(map[string]struct{}, len(allowedDepartmentIDs))
	for _, did := range allowedDepartmentIDs {
		allowedSet[did] = struct{}{}
	}
	all, _, err := s.ListOrgMembers(orgID, 1, 1000000, keyword, statusFilter, "", accountTypeFilter...)
	if err != nil {
		return nil, 0, err
	}
	s.mu.RLock()
	filtered := make([]domain.OrgMember, 0)
	for _, m := range all {
		if includeSelfUserID != "" && m.UserID == includeSelfUserID {
			filtered = append(filtered, m)
			continue
		}
		for _, md := range s.orgMemberDepartments[orgMemberKey(orgID, m.UserID)] {
			if _, ok := allowedSet[md.DepartmentID]; ok {
				filtered = append(filtered, m)
				break
			}
		}
	}
	s.mu.RUnlock()
	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgMember{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}
