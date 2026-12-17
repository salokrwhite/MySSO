package memory

import (
	"mysso/backend/internal/domain"
	"sort"
	"strings"
	"time"
)

func (s *MemoryStore) CountOrgGroupMembersByOrg(orgID string) (map[string]domain.OrgGroupStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]domain.OrgGroupStats)
	for gid, grp := range s.developerGroups {
		if grp.OrgID != orgID {
			continue
		}
		st := domain.OrgGroupStats{GroupID: gid}
		for uid := range s.developerGroupMembers[gid] {
			if _, ok := s.orgMembers[orgMemberKey(orgID, uid)]; !ok {
				continue
			}
			st.MemberCount++
			if u, ok := s.users[uid]; ok && u.AccountType == domain.AccountTypeManaged {
				st.ManagedCount++
			} else {
				st.PersonalCount++
			}
		}
		out[gid] = st
	}
	return out, nil
}

func (s *MemoryStore) ListOrgGroupMembersPage(orgID, groupID string, filter domain.OrgGroupMemberFilter) ([]domain.OrgGroupMemberItem, int, domain.OrgGroupMemberSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var summary domain.OrgGroupMemberSummary
	matched := make([]domain.OrgGroupMemberItem, 0)
	kw := strings.ToLower(strings.TrimSpace(filter.Keyword))

	for uid, addedAt := range s.developerGroupMembers[groupID] {
		om, ok := s.orgMembers[orgMemberKey(orgID, uid)]
		if !ok {
			continue
		}
		u, ok := s.users[uid]
		if !ok {
			continue
		}
		depts := s.orgMemberDepartments[orgMemberKey(orgID, uid)]
		deptIDs := make([]string, 0, len(depts))
		for _, d := range depts {
			deptIDs = append(deptIDs, d.DepartmentID)
		}
		if len(filter.AllowedDepartmentIDs) > 0 || strings.TrimSpace(filter.IncludeSelfUserID) != "" {
			inScope := strings.TrimSpace(filter.IncludeSelfUserID) != "" && om.UserID == strings.TrimSpace(filter.IncludeSelfUserID)
			if !inScope && len(filter.AllowedDepartmentIDs) > 0 {
				allowedSet := make(map[string]struct{}, len(filter.AllowedDepartmentIDs))
				for _, ad := range filter.AllowedDepartmentIDs {
					allowedSet[ad] = struct{}{}
				}
				for _, did := range deptIDs {
					if _, ok := allowedSet[did]; ok {
						inScope = true
						break
					}
				}
			}
			if !inScope {
				continue
			}
		}
		summary.Total++
		if u.AccountType == domain.AccountTypeManaged {
			summary.ManagedCount++
		} else {
			summary.PersonalCount++
		}
		if om.Status == domain.OrgMemberSuspended {
			summary.SuspendedCount++
		}
		if kw != "" {
			if !strings.Contains(strings.ToLower(u.Email), kw) &&
				!strings.Contains(strings.ToLower(u.DisplayName), kw) &&
				!strings.Contains(strings.ToLower(om.EmployeeNo), kw) {
				continue
			}
		}
		if filter.AccountType != "" && string(u.AccountType) != filter.AccountType {
			continue
		}
		if filter.Status != "" && string(om.Status) != filter.Status {
			continue
		}
		if filter.DepartmentID != "" {
			found := false
			deptPrefix := ""
			if dept, exists := s.orgDepartments[filter.DepartmentID]; exists && dept.OrgID == orgID {
				deptPrefix = dept.Path
			}
			for _, did := range deptIDs {
				if did == filter.DepartmentID {
					found = true
					break
				}
				if deptPrefix != "" {
					if d, exists := s.orgDepartments[did]; exists && strings.HasPrefix(d.Path, deptPrefix+"/") {
						found = true
						break
					}
				}
			}
			if !found {
				continue
			}
		}
		if addedAt.IsZero() {
			addedAt = om.JoinedAt
		}
		matched = append(matched, domain.OrgGroupMemberItem{
			UserID:        om.UserID,
			Email:         u.Email,
			Phone:         u.Phone,
			DisplayName:   u.DisplayName,
			AccountType:   u.AccountType,
			Status:        om.Status,
			EmployeeNo:    om.EmployeeNo,
			Title:         om.Title,
			DepartmentIDs: deptIDs,
			AddedAt:       addedAt,
		})
	}

	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].AddedAt.Equal(matched[j].AddedAt) {
			return matched[i].AddedAt.After(matched[j].AddedAt)
		}
		return matched[i].UserID < matched[j].UserID
	})
	total := len(matched)
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.OrgGroupMemberItem{}, total, summary, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return matched[start:end], total, summary, nil
}

func (s *MemoryStore) BatchAddOrgGroupMembers(groupID string, userIDs []string, createdAt time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	if s.developerGroupMembers[groupID] == nil {
		s.developerGroupMembers[groupID] = make(map[string]time.Time)
	}
	added := 0
	for _, uid := range userIDs {
		if _, exists := s.developerGroupMembers[groupID][uid]; !exists {
			s.developerGroupMembers[groupID][uid] = createdAt
			added++
		}
	}
	return added, nil
}

func (s *MemoryStore) BatchRemoveOrgGroupMembers(groupID string, userIDs []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	members := s.developerGroupMembers[groupID]
	if members == nil {
		return 0, nil
	}
	removed := 0
	for _, uid := range userIDs {
		if _, exists := members[uid]; exists {
			delete(members, uid)
			removed++
		}
	}
	return removed, nil
}

func (s *MemoryStore) RemoveSuspendedOrgGroupMembersWithIDs(orgID, groupID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	members := s.developerGroupMembers[groupID]
	if members == nil {
		return []string{}, nil
	}
	removed := make([]string, 0)
	for uid := range members {
		if om, ok := s.orgMembers[orgMemberKey(orgID, uid)]; ok && om.Status == domain.OrgMemberSuspended {
			delete(members, uid)
			removed = append(removed, uid)
		}
	}
	return removed, nil
}

func (s *MemoryStore) ListUserGroupIDsByOrgUsers(orgID string, userIDs []string) (map[string][]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]string)
	uSet := make(map[string]struct{}, len(userIDs))
	for _, uid := range userIDs {
		uSet[uid] = struct{}{}
	}
	for gid, grp := range s.developerGroups {
		if grp.OrgID != orgID {
			continue
		}
		for uid := range s.developerGroupMembers[gid] {
			if _, ok := uSet[uid]; ok {
				out[uid] = append(out[uid], gid)
			}
		}
	}
	return out, nil
}

func (s *MemoryStore) ListExistingGroupMemberIDs(groupID string, userIDs []string) (map[string]bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]bool)
	members := s.developerGroupMembers[groupID]
	for _, uid := range userIDs {
		if _, ok := members[uid]; ok {
			out[uid] = true
		}
	}
	return out, nil
}

func (s *MemoryStore) FilterOrgMemberUserIDs(orgID string, userIDs []string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	valid := make([]string, 0, len(userIDs))
	for _, uid := range userIDs {
		if _, ok := s.orgMembers[orgMemberKey(orgID, uid)]; ok {
			valid = append(valid, uid)
		}
	}
	return valid, nil
}

func (s *MemoryStore) ListOrgMemberUserIDsByDepartment(orgID, departmentID string, includeSub bool) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0)
	seen := make(map[string]struct{})
	if !includeSub {
		for _, om := range s.orgMembers {
			if om.OrgID != orgID {
				continue
			}
			for _, d := range s.orgMemberDepartments[orgMemberKey(orgID, om.UserID)] {
				if d.DepartmentID == departmentID {
					if _, dup := seen[om.UserID]; !dup {
						seen[om.UserID] = struct{}{}
						ids = append(ids, om.UserID)
					}
					break
				}
			}
		}
		return ids, nil
	}

	dept, ok := s.orgDepartments[departmentID]
	if !ok || dept.OrgID != orgID {
		return []string{}, nil
	}
	trimmedPath := strings.TrimRight(strings.TrimSpace(dept.Path), "/")
	prefix := ""
	if trimmedPath != "" {
		prefix = trimmedPath + "/"
	}
	deptSet := make(map[string]struct{})
	for _, d := range s.orgDepartments {
		if d.OrgID != orgID {
			continue
		}
		if d.ID == departmentID || (prefix != "" && strings.HasPrefix(d.Path, prefix)) {
			deptSet[d.ID] = struct{}{}
		}
	}
	for _, om := range s.orgMembers {
		if om.OrgID != orgID {
			continue
		}
		for _, md := range s.orgMemberDepartments[orgMemberKey(orgID, om.UserID)] {
			if _, match := deptSet[md.DepartmentID]; match {
				if _, dup := seen[om.UserID]; !dup {
					seen[om.UserID] = struct{}{}
					ids = append(ids, om.UserID)
				}
				break
			}
		}
	}
	return ids, nil
}

func (s *MemoryStore) FindOrgMembersByIdentifiers(orgID string, identifiers []string) ([]domain.OrgMember, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	needles := make(map[string]struct{}, len(identifiers))
	for _, idf := range identifiers {
		needles[strings.ToLower(strings.TrimSpace(idf))] = struct{}{}
	}
	out := make([]domain.OrgMember, 0)
	for _, om := range s.orgMembers {
		if om.OrgID != orgID {
			continue
		}
		u, ok := s.users[om.UserID]
		if !ok {
			continue
		}
		_, matchEmail := needles[strings.ToLower(u.Email)]
		_, matchEmp := needles[strings.ToLower(om.EmployeeNo)]
		if matchEmail || (om.EmployeeNo != "" && matchEmp) {
			copyMember := om
			copyMember.Email = u.Email
			copyMember.Phone = u.Phone
			copyMember.DisplayName = u.DisplayName
			copyMember.AccountType = u.AccountType
			copyMember.UserStatus = u.Status
			out = append(out, copyMember)
		}
	}
	return out, nil
}
