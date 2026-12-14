package memory

import (
	"fmt"
	"sort"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) CreateRole(role domain.RBACRole) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.roles {
		if existing.Scope == role.Scope && existing.OrgID == role.OrgID && existing.Code == role.Code {
			return fmt.Errorf("role code already exists")
		}
	}
	if role.DataScope == "" {
		role.DataScope = domain.RoleDataScopeAll
	}
	s.roles[role.ID] = role
	return nil
}

func (s *MemoryStore) GetRole(id string) (domain.RBACRole, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.roles[id]
	if !ok {
		return domain.RBACRole{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) FindRoleByCode(scope domain.RoleScope, orgID, code string) (domain.RBACRole, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.roles {
		if r.Scope == scope && r.OrgID == orgID && r.Code == code {
			return r, nil
		}
	}
	return domain.RBACRole{}, ErrNotFound
}

func (s *MemoryStore) ListRoles(scope domain.RoleScope, orgID string) ([]domain.RBACRole, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.RBACRole{}
	for _, r := range s.roles {
		if r.Scope == scope && r.OrgID == orgID {
			items = append(items, r)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsBuiltin != items[j].IsBuiltin {
			return items[i].IsBuiltin
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) UpdateRole(role domain.RBACRole) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.roles[role.ID]; !ok {
		return ErrNotFound
	}
	s.roles[role.ID] = role
	return nil
}

func (s *MemoryStore) DeleteRole(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	role, ok := s.roles[id]
	if !ok {
		return ErrNotFound
	}
	if role.IsBuiltin {
		return fmt.Errorf("cannot delete builtin role")
	}
	delete(s.roles, id)
	for bk, b := range s.roleBindings {
		if b.RoleID == id {
			delete(s.roleBindings, bk)
		}
	}
	for ik, inv := range s.orgInvitations {
		if inv.RoleID == id && inv.Status == domain.OrgInvitationPending {
			inv.RoleID = ""
			s.orgInvitations[ik] = inv
		}
	}
	return nil
}

func (s *MemoryStore) CreateRoleBinding(binding domain.RoleBinding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.roleBindings {
		if existing.Scope == binding.Scope && existing.OrgID == binding.OrgID && existing.SubjectType == binding.SubjectType && existing.SubjectID == binding.SubjectID && existing.RoleID == binding.RoleID {
			return nil
		}
	}
	s.roleBindings[binding.ID] = binding
	return nil
}

func (s *MemoryStore) DeleteRoleBinding(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.roleBindings[id]; !ok {
		return ErrNotFound
	}
	delete(s.roleBindings, id)
	return nil
}

func (s *MemoryStore) DeleteRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for bk, b := range s.roleBindings {
		if b.Scope == scope && b.OrgID == orgID && b.SubjectType == subjectType && b.SubjectID == subjectID {
			delete(s.roleBindings, bk)
		}
	}
	return nil
}

func (s *MemoryStore) ReplaceRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, bindings []domain.RoleBinding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for bk, b := range s.roleBindings {
		if b.Scope == scope && b.OrgID == orgID && b.SubjectType == subjectType && b.SubjectID == subjectID {
			delete(s.roleBindings, bk)
		}
	}
	seenRoles := make(map[string]struct{}, len(bindings))
	for _, binding := range bindings {
		if _, dup := seenRoles[binding.RoleID]; dup {
			continue
		}
		seenRoles[binding.RoleID] = struct{}{}
		binding.Scope = scope
		binding.OrgID = orgID
		binding.SubjectType = subjectType
		binding.SubjectID = subjectID
		s.roleBindings[binding.ID] = binding
	}
	return nil
}

func (s *MemoryStore) ListRoleBindings(scope domain.RoleScope, orgID string) ([]domain.RoleBinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.RoleBinding{}
	for _, b := range s.roleBindings {
		if b.Scope == scope && b.OrgID == orgID {
			if r, ok := s.roles[b.RoleID]; ok {
				b.RoleCode = r.Code
				b.RoleName = r.Name
			}
			items = append(items, b)
		}
	}
	return items, nil
}

func (s *MemoryStore) ListRoleBindingsBySubjects(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectIDs []string) ([]domain.RoleBinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := map[string]struct{}{}
	for _, id := range subjectIDs {
		set[id] = struct{}{}
	}
	items := []domain.RoleBinding{}
	for _, b := range s.roleBindings {
		if b.Scope == scope && b.OrgID == orgID && b.SubjectType == subjectType {
			if _, ok := set[b.SubjectID]; ok {
				if r, exists := s.roles[b.RoleID]; exists {
					b.RoleCode = r.Code
					b.RoleName = r.Name
				}
				items = append(items, b)
			}
		}
	}
	return items, nil
}

func (s *MemoryStore) ListRoleBindingsByRole(roleID string) ([]domain.RoleBinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.RoleBinding{}
	for _, b := range s.roleBindings {
		if b.RoleID == roleID {
			if r, exists := s.roles[b.RoleID]; exists {
				b.RoleCode = r.Code
				b.RoleName = r.Name
			}
			items = append(items, b)
		}
	}
	return items, nil
}
