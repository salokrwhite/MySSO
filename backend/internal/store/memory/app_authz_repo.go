package memory

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) ListAppResources(appID string) ([]domain.AppResource, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	aid := strings.TrimSpace(appID)
	out := []domain.AppResource{}
	for _, r := range s.appResources {
		if r.AppID == aid {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (s *MemoryStore) GetAppResource(id string) (domain.AppResource, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.appResources[strings.TrimSpace(id)]
	if !ok {
		return domain.AppResource{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) CreateAppResource(res domain.AppResource) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.appResources {
		if existing.AppID == res.AppID && existing.Code == res.Code {
			return fmt.Errorf("duplicate app resource code")
		}
	}
	s.appResources[res.ID] = res
	return nil
}

func (s *MemoryStore) UpdateAppResource(res domain.AppResource) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.appResources[res.ID]
	if !ok || existing.AppID != res.AppID {
		return ErrNotFound
	}
	for _, other := range s.appResources {
		if other.ID != res.ID && other.AppID == res.AppID && other.Code == res.Code {
			return fmt.Errorf("duplicate app resource code")
		}
	}
	s.appResources[res.ID] = res
	return nil
}

func (s *MemoryStore) DeleteAppResource(appID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	aid := strings.TrimSpace(appID)
	rid := strings.TrimSpace(id)
	existing, ok := s.appResources[rid]
	if !ok || existing.AppID != aid {
		return ErrNotFound
	}
	delete(s.appResources, rid)
	for _, resSet := range s.appRoleResources {
		delete(resSet, rid)
	}
	return nil
}

func (s *MemoryStore) ListAppRoles(appID string) ([]domain.AppRole, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	aid := strings.TrimSpace(appID)
	out := []domain.AppRole{}
	for _, r := range s.appRoles {
		if r.AppID == aid {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (s *MemoryStore) GetAppRole(id string) (domain.AppRole, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.appRoles[strings.TrimSpace(id)]
	if !ok {
		return domain.AppRole{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) CreateAppRole(role domain.AppRole) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.appRoles {
		if existing.AppID == role.AppID && existing.Code == role.Code {
			return fmt.Errorf("duplicate app role code")
		}
	}
	s.appRoles[role.ID] = role
	return nil
}

func (s *MemoryStore) UpdateAppRole(role domain.AppRole) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.appRoles[role.ID]
	if !ok || existing.AppID != role.AppID {
		return ErrNotFound
	}
	for _, other := range s.appRoles {
		if other.ID != role.ID && other.AppID == role.AppID && other.Code == role.Code {
			return fmt.Errorf("duplicate app role code")
		}
	}
	s.appRoles[role.ID] = role
	return nil
}

func (s *MemoryStore) DeleteAppRole(appID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	aid := strings.TrimSpace(appID)
	rid := strings.TrimSpace(id)
	existing, ok := s.appRoles[rid]
	if !ok || existing.AppID != aid {
		return ErrNotFound
	}
	delete(s.appRoles, rid)
	delete(s.appRoleResources, rid)
	for bid, b := range s.appRoleBindings {
		if b.AppID == aid && b.RoleID == rid {
			delete(s.appRoleBindings, bid)
		}
	}
	return nil
}

func (s *MemoryStore) ListAppRoleResourceIDs(roleID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := s.appRoleResources[strings.TrimSpace(roleID)]
	out := make([]string, 0, len(set))
	for rid := range set {
		out = append(out, rid)
	}
	sort.Strings(out)
	return out, nil
}

func (s *MemoryStore) ListAppRoleResourceMapByApp(appID string) (map[string][]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	aid := strings.TrimSpace(appID)
	out := map[string][]string{}
	for roleID, role := range s.appRoles {
		if role.AppID != aid {
			continue
		}
		set := s.appRoleResources[roleID]
		list := make([]string, 0, len(set))
		for resID := range set {
			list = append(list, resID)
		}
		sort.Strings(list)
		out[roleID] = list
	}
	return out, nil
}

func (s *MemoryStore) ReplaceAppRoleResources(roleID string, resourceIDs []string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rid := strings.TrimSpace(roleID)
	set := make(map[string]struct{}, len(resourceIDs))
	for _, resID := range resourceIDs {
		trimmed := strings.TrimSpace(resID)
		if trimmed != "" {
			set[trimmed] = struct{}{}
		}
	}
	s.appRoleResources[rid] = set
	return nil
}

func (s *MemoryStore) ListAppRoleBindings(appID string) ([]domain.AppRoleBinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	aid := strings.TrimSpace(appID)
	out := []domain.AppRoleBinding{}
	for _, b := range s.appRoleBindings {
		if b.AppID == aid {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (s *MemoryStore) CreateAppRoleBinding(binding domain.AppRoleBinding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, existing := range s.appRoleBindings {
		if existing.AppID == binding.AppID &&
			existing.RoleID == binding.RoleID &&
			existing.SubjectType == binding.SubjectType &&
			existing.SubjectID == binding.SubjectID {
			existing.IncludeSubDepartments = binding.IncludeSubDepartments
			s.appRoleBindings[id] = existing
			return nil
		}
	}
	s.appRoleBindings[binding.ID] = binding
	return nil
}

func (s *MemoryStore) DeleteAppRoleBinding(appID, bindingID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	aid := strings.TrimSpace(appID)
	bid := strings.TrimSpace(bindingID)
	existing, ok := s.appRoleBindings[bid]
	if !ok || existing.AppID != aid {
		return ErrNotFound
	}
	delete(s.appRoleBindings, bid)
	return nil
}

func (s *MemoryStore) DeleteAppRoleBindingsBySubject(subjectType domain.AppRoleSubjectType, subjectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sid := strings.TrimSpace(subjectID)
	for bid, b := range s.appRoleBindings {
		if b.SubjectType == subjectType && b.SubjectID == sid {
			delete(s.appRoleBindings, bid)
		}
	}
	return nil
}
