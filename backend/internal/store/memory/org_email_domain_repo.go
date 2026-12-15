package memory

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func (s *MemoryStore) ListOrgEmailDomains(orgID string) ([]domain.OrgEmailDomain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	orgID = strings.TrimSpace(orgID)
	items := []domain.OrgEmailDomain{}
	for _, item := range s.orgEmailDomains {
		if item.OrgID == orgID {
			item.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(item.Domain)
			item.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(item.VerificationToken)
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		return items[i].Domain < items[j].Domain
	})
	return items, nil
}

func (s *MemoryStore) ListAllOrgEmailDomains() ([]domain.OrgEmailDomain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.OrgEmailDomain, 0, len(s.orgEmailDomains))
	for _, item := range s.orgEmailDomains {
		item.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(item.Domain)
		item.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(item.VerificationToken)
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		return items[i].Domain < items[j].Domain
	})
	return items, nil
}

func orgEmailDomainKey(orgID, domainName string) string {
	return strings.TrimSpace(orgID) + "::" + strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
}

func (s *MemoryStore) GetOrgEmailDomain(domainName string) (domain.OrgEmailDomain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	var best *domain.OrgEmailDomain
	for _, item := range s.orgEmailDomains {
		if item.Domain != normalized {
			continue
		}
		candidate := item
		if candidate.Status == domain.OrgEmailDomainVerified {
			candidate.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(candidate.Domain)
			candidate.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(candidate.VerificationToken)
			return candidate, nil
		}
		if best == nil || candidate.CreatedAt.Before(best.CreatedAt) {
			best = &candidate
		}
	}
	if best == nil {
		return domain.OrgEmailDomain{}, ErrNotFound
	}
	best.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(best.Domain)
	best.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(best.VerificationToken)
	return *best, nil
}

func (s *MemoryStore) GetOrgEmailDomainByOrg(orgID, domainName string) (domain.OrgEmailDomain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.orgEmailDomains[orgEmailDomainKey(orgID, domainName)]
	if !ok {
		return domain.OrgEmailDomain{}, ErrNotFound
	}
	item.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(item.Domain)
	item.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(item.VerificationToken)
	return item, nil
}

func (s *MemoryStore) CreateOrgEmailDomain(item domain.OrgEmailDomain) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item.Domain), "@")))
	if normalized == "" {
		return fmt.Errorf("domain is required")
	}
	orgID := strings.TrimSpace(item.OrgID)
	now := item.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	for _, existing := range s.orgEmailDomains {
		if existing.Domain != normalized {
			continue
		}
		if existing.OrgID == orgID {
			return fmt.Errorf("email domain %s is already added to this organization", normalized)
		}
		if existing.Status == domain.OrgEmailDomainVerified {
			return fmt.Errorf("email domain %s is already bound to another organization", normalized)
		}
	}
	item.OrgID = orgID
	item.Domain = normalized
	if item.Status == "" {
		item.Status = domain.OrgEmailDomainPending
	}
	item.CreatedAt = now
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = now
	}
	item.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(normalized)
	item.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(item.VerificationToken)
	s.orgEmailDomains[orgEmailDomainKey(orgID, normalized)] = item
	return nil
}

func (s *MemoryStore) MarkOrgEmailDomainVerified(orgID, domainName string, verifiedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	orgID = strings.TrimSpace(orgID)
	for _, existing := range s.orgEmailDomains {
		if existing.Domain == normalized && existing.Status == domain.OrgEmailDomainVerified && existing.OrgID != orgID {
			return fmt.Errorf("email domain %s is already bound to another organization", normalized)
		}
	}
	key := orgEmailDomainKey(orgID, normalized)
	item, ok := s.orgEmailDomains[key]
	if !ok {
		return ErrNotFound
	}
	item.Status = domain.OrgEmailDomainVerified
	item.VerifiedAt = &verifiedAt
	item.UpdatedAt = verifiedAt
	s.orgEmailDomains[key] = item
	for k, existing := range s.orgEmailDomains {
		if existing.Domain == normalized && existing.OrgID != orgID && existing.Status != domain.OrgEmailDomainVerified {
			delete(s.orgEmailDomains, k)
		}
	}
	return nil
}

func (s *MemoryStore) DeleteOrgEmailDomain(orgID, domainName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgEmailDomainKey(orgID, domainName)
	if _, ok := s.orgEmailDomains[key]; !ok {
		return ErrNotFound
	}
	delete(s.orgEmailDomains, key)
	return nil
}

func (s *MemoryStore) ReplaceOrgVerifiedEmailDomains(orgID string, domains []string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	orgID = strings.TrimSpace(orgID)
	normalized := make([]string, 0, len(domains))
	seen := map[string]struct{}{}
	for _, raw := range domains {
		d := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "@")))
		if d == "" {
			continue
		}
		if _, dup := seen[d]; dup {
			continue
		}
		seen[d] = struct{}{}
		for _, existing := range s.orgEmailDomains {
			if existing.Domain == d && existing.Status == domain.OrgEmailDomainVerified && existing.OrgID != orgID {
				return fmt.Errorf("email domain %s is already bound to another organization", d)
			}
		}
		normalized = append(normalized, d)
	}
	for k, existing := range s.orgEmailDomains {
		if existing.OrgID == orgID {
			delete(s.orgEmailDomains, k)
		}
	}
	for _, d := range normalized {
		for k, existing := range s.orgEmailDomains {
			if existing.Domain == d && existing.OrgID != orgID && existing.Status != domain.OrgEmailDomainVerified {
				delete(s.orgEmailDomains, k)
			}
		}
		tok := strings.ReplaceAll(uuid.NewString(), "-", "") + strings.ReplaceAll(uuid.NewString(), "-", "")
		vAt := now
		s.orgEmailDomains[orgEmailDomainKey(orgID, d)] = domain.OrgEmailDomain{
			Domain:            d,
			OrgID:             orgID,
			VerificationToken: tok,
			Status:            domain.OrgEmailDomainVerified,
			DNSTXTHost:        domain.FormatOrgEmailDomainTXTHost(d),
			DNSTXTValue:       domain.FormatOrgEmailDomainTXTValue(tok),
			VerifiedAt:        &vAt,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
	}
	return nil
}

func (s *MemoryStore) FindActiveOrgByVerifiedEmailDomain(domainName string) (domain.Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	for _, item := range s.orgEmailDomains {
		if item.Domain == normalized && item.Status == domain.OrgEmailDomainVerified {
			org, exists := s.organizations[item.OrgID]
			if !exists || org.Status != domain.OrgStatusActive {
				return domain.Organization{}, ErrNotFound
			}
			return org, nil
		}
	}
	return domain.Organization{}, ErrNotFound
}
