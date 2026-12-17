package memory

import (
	"errors"
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) ListAPIResourcesByOrg(orgID string) ([]domain.APIResource, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	oid := strings.TrimSpace(orgID)
	out := make([]domain.APIResource, 0)
	for _, r := range s.apiResources {
		if r.OrgID == oid {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b domain.APIResource) int {
		if b.UpdatedAt.After(a.UpdatedAt) {
			return 1
		}
		if a.UpdatedAt.After(b.UpdatedAt) {
			return -1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

func (s *MemoryStore) GetAPIResource(id string) (domain.APIResource, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.apiResources[strings.TrimSpace(id)]
	if !ok {
		return domain.APIResource{}, ErrNotFound
	}
	return item, nil
}

func (s *MemoryStore) FindAPIResourceByIdentifier(identifier string) (domain.APIResource, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := strings.TrimSpace(identifier)
	for _, item := range s.apiResources {
		if item.Identifier == target {
			return item, nil
		}
	}
	return domain.APIResource{}, ErrNotFound
}

func (s *MemoryStore) UpsertAPIResource(res domain.APIResource) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.apiResources[res.ID]; ok && existing.OrgID != res.OrgID {
		return errors.New("api resource does not belong to target scope")
	}
	if res.UpdatedAt.IsZero() {
		res.UpdatedAt = time.Now().UTC()
	}
	if res.CreatedAt.IsZero() {
		res.CreatedAt = res.UpdatedAt
	}
	s.apiResources[res.ID] = res
	return nil
}

func (s *MemoryStore) DeleteAPIResourceByOrg(orgID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.apiResources[strings.TrimSpace(id)]
	if !ok || item.OrgID != strings.TrimSpace(orgID) {
		return ErrNotFound
	}
	delete(s.apiResources, item.ID)
	return nil
}

func delegationKey(orgID string, rt domain.OrgResourceType, resID, userID string) string {
	return strings.TrimSpace(orgID) + "|" + string(rt) + "|" + strings.TrimSpace(resID) + "|" + strings.TrimSpace(userID)
}

func (s *MemoryStore) ListOrgResourceDelegations(orgID string, resourceType domain.OrgResourceType, resourceID string) ([]domain.OrgResourceDelegation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	oid := strings.TrimSpace(orgID)
	rid := strings.TrimSpace(resourceID)
	out := make([]domain.OrgResourceDelegation, 0)
	for _, d := range s.orgDelegations {
		if d.OrgID == oid && d.ResourceType == resourceType && d.ResourceID == rid {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *MemoryStore) ListUserOrgResourceDelegations(orgID, userID string) ([]domain.OrgResourceDelegation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	oid := strings.TrimSpace(orgID)
	uid := strings.TrimSpace(userID)
	out := make([]domain.OrgResourceDelegation, 0)
	for _, d := range s.orgDelegations {
		if d.OrgID == oid && d.UserID == uid {
			out = append(out, d)
		}
	}
	return out, nil
}

func (s *MemoryStore) UpsertOrgResourceDelegation(item domain.OrgResourceDelegation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = time.Now().UTC()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = item.UpdatedAt
	}
	s.orgDelegations[delegationKey(item.OrgID, item.ResourceType, item.ResourceID, item.UserID)] = item
	return nil
}

func (s *MemoryStore) DeleteOrgResourceDelegation(orgID string, resourceType domain.OrgResourceType, resourceID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.orgDelegations, delegationKey(orgID, resourceType, resourceID, userID))
	return nil
}

func (s *MemoryStore) DeleteOrgResourceDelegationsByResource(orgID string, resourceType domain.OrgResourceType, resourceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	oid := strings.TrimSpace(orgID)
	rid := strings.TrimSpace(resourceID)
	for k, d := range s.orgDelegations {
		if d.OrgID == oid && d.ResourceType == resourceType && d.ResourceID == rid {
			delete(s.orgDelegations, k)
		}
	}
	return nil
}

func (s *MemoryStore) DeleteOrgResourceDelegationsByUser(orgID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	oid := strings.TrimSpace(orgID)
	uid := strings.TrimSpace(userID)
	for k, d := range s.orgDelegations {
		if d.OrgID == oid && d.UserID == uid {
			delete(s.orgDelegations, k)
		}
	}
	return nil
}
