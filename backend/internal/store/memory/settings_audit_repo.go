package memory

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MemoryStore) AppendAudit(log domain.AuditLog) {
	log = store.NormalizeAuditLog(log)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditLogs = append([]domain.AuditLog{log}, s.auditLogs...)
}

func (s *MemoryStore) ListAuditPaginated(page, pageSize int) ([]domain.AuditLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	all := make([]domain.AuditLog, 0, len(s.auditLogs))
	for _, log := range s.auditLogs {
		if isAuditViewLog(log) {
			all = append(all, log)
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.AuditLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(all[start:end]), total, nil
}

func isAuditViewLog(log domain.AuditLog) bool {
	return log.Category == "" || log.Category == domain.AuditLogCategoryAudit
}

func (s *MemoryStore) CountAuditLogs() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, log := range s.auditLogs {
		if isAuditViewLog(log) {
			count++
		}
	}
	return count, nil
}

func (s *MemoryStore) listAuditByTarget(targetID string) []domain.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.AuditLog{}
	for _, log := range s.auditLogs {
		if log.TargetID == targetID && isAuditViewLog(log) {
			items = append(items, log)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (s *MemoryStore) ListAuditByTargetPaginated(targetID string, page, pageSize int) ([]domain.AuditLog, int, error) {
	all := s.listAuditByTarget(targetID)
	total := len(all)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.AuditLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(all[start:end]), total, nil
}

func (s *MemoryStore) DeleteAuditLogs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	for _, log := range s.auditLogs {
		if _, selected := idSet[log.ID]; selected && isAuditViewLog(log) {
			if log.SubjectUserID != "" {
				log.Category = domain.AuditLogCategoryUserOperation
				log.Scope = domain.AuditLogScopeUser
				kept = append(kept, log)
			}
			continue
		}
		kept = append(kept, log)
	}
	s.auditLogs = kept
	return nil
}

func (s *MemoryStore) DeleteAuditLogsByTarget(targetID string, startAt, endAt *time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	var cleared int64
	for _, log := range s.auditLogs {
		if log.TargetID != targetID || !isAuditViewLog(log) {
			kept = append(kept, log)
			continue
		}
		if startAt != nil && log.CreatedAt.Before(*startAt) {
			kept = append(kept, log)
			continue
		}
		if endAt != nil && log.CreatedAt.After(*endAt) {
			kept = append(kept, log)
			continue
		}
		cleared++
		if log.SubjectUserID != "" {
			log.Category = domain.AuditLogCategoryUserOperation
			log.Scope = domain.AuditLogScopeUser
			kept = append(kept, log)
		}
	}
	s.auditLogs = kept
	return cleared, nil
}

func (s *MemoryStore) AppendUserOperationLog(log domain.UserOperationLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditLogs = append([]domain.AuditLog{store.UserOperationToAuditLog(log)}, s.auditLogs...)
}

func (s *MemoryStore) ListUserOperationLogs(userID string, page, pageSize int) ([]domain.UserOperationLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]domain.UserOperationLog, 0)
	for _, log := range s.auditLogs {
		if log.SubjectUserID == userID && log.SubjectUserID != "" {
			filtered = append(filtered, auditLogToUserOperation(log))
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := len(filtered)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.UserOperationLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(filtered[start:end]), total, nil
}

func auditLogToUserOperation(log domain.AuditLog) domain.UserOperationLog {
	return domain.UserOperationLog{
		ID:        log.ID,
		UserID:    log.SubjectUserID,
		Action:    log.Action,
		TargetID:  log.TargetID,
		Detail:    log.Detail,
		CreatedAt: log.CreatedAt,
	}
}

func (s *MemoryStore) DeleteUserOperationLogs(userID string, startAt, endAt *time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	var changed int64
	for _, log := range s.auditLogs {
		if log.SubjectUserID != userID || log.SubjectUserID == "" {
			kept = append(kept, log)
			continue
		}
		if startAt != nil && log.CreatedAt.Before(*startAt) {
			kept = append(kept, log)
			continue
		}
		if endAt != nil && log.CreatedAt.After(*endAt) {
			kept = append(kept, log)
			continue
		}
		changed++
		if log.Category == domain.AuditLogCategoryUserOperation {
			continue
		}
		log.SubjectUserID = ""
		log.Scope = domain.AuditLogScopePlatform
		kept = append(kept, log)
	}
	s.auditLogs = kept
	return changed, nil
}

func (s *MemoryStore) AppendEmailSendLog(log domain.EmailSendLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emailSendLogs = append([]domain.EmailSendLog{log}, s.emailSendLogs...)
}

func (s *MemoryStore) ListEmailSendLogsPaginated(page, pageSize int, keyword string) ([]domain.EmailSendLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]domain.EmailSendLog, 0, len(s.emailSendLogs))
	for _, item := range s.emailSendLogs {
		if kw != "" && !strings.Contains(strings.ToLower(item.TargetEmail), kw) && !strings.Contains(strings.ToLower(item.AccountEmail), kw) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.EmailSendLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(filtered[start:end]), total, nil
}

func (s *MemoryStore) DeleteEmailSendLogs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	filtered := s.emailSendLogs[:0]
	for _, log := range s.emailSendLogs {
		if _, shouldDelete := idSet[log.ID]; shouldDelete {
			continue
		}
		filtered = append(filtered, log)
	}
	s.emailSendLogs = filtered
	return nil
}

func (s *MemoryStore) AppendPhoneSendLog(log domain.PhoneSendLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phoneSendLogs = append([]domain.PhoneSendLog{log}, s.phoneSendLogs...)
}

func (s *MemoryStore) ListPhoneSendLogsPaginated(page, pageSize int, keyword string) ([]domain.PhoneSendLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]domain.PhoneSendLog, 0, len(s.phoneSendLogs))
	for _, item := range s.phoneSendLogs {
		if kw != "" && !strings.Contains(strings.ToLower(item.TargetPhone), kw) && !strings.Contains(strings.ToLower(item.AccountEmail), kw) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.PhoneSendLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(filtered[start:end]), total, nil
}

func (s *MemoryStore) DeletePhoneSendLogs(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	filtered := s.phoneSendLogs[:0]
	for _, log := range s.phoneSendLogs {
		if _, shouldDelete := idSet[log.ID]; shouldDelete {
			continue
		}
		filtered = append(filtered, log)
	}
	s.phoneSendLogs = filtered
	return nil
}

func (s *MemoryStore) ListPolicies() []domain.GatewayPolicy {
	return s.ListPoliciesByOrg("")
}

func (s *MemoryStore) ListPoliciesByOrg(orgID string) []domain.GatewayPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	policies := make([]domain.GatewayPolicy, 0, len(s.policies))
	for _, policy := range s.policies {
		if policy.OrgID == orgID {
			if strings.TrimSpace(policy.AllowedTokenTypes) == "" {
				policy.AllowedTokenTypes = "any"
			}
			policies = append(policies, policy)
		}
	}
	sort.SliceStable(policies, func(i, j int) bool {
		return policies[i].UpdatedAt.After(policies[j].UpdatedAt)
	})
	return policies
}

func (s *MemoryStore) CountPolicies() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, policy := range s.policies {
		if policy.OrgID == "" {
			count++
		}
	}
	return count, nil
}

func (s *MemoryStore) GetPolicy(id string) (domain.GatewayPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	if !ok {
		return domain.GatewayPolicy{}, ErrNotFound
	}
	if strings.TrimSpace(p.AllowedTokenTypes) == "" {
		p.AllowedTokenTypes = "any"
	}
	return p, nil
}

func (s *MemoryStore) UpsertPolicy(policy domain.GatewayPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.policies == nil {
		s.policies = map[string]domain.GatewayPolicy{}
	}
	if existing, ok := s.policies[policy.ID]; ok && existing.OrgID != policy.OrgID {
		return fmt.Errorf("gateway policy belongs to another organization")
	}
	policy.RequiredAudience = strings.TrimSpace(policy.RequiredAudience)
	policy.AllowedTokenTypes = strings.TrimSpace(policy.AllowedTokenTypes)
	if policy.AllowedTokenTypes == "" {
		policy.AllowedTokenTypes = "any"
	}
	s.policies[policy.ID] = policy
	return nil
}

func (s *MemoryStore) DeletePolicyByOrg(orgID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.policies[id]
	if !ok || p.OrgID != orgID {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}

func (s *MemoryStore) GetSettings(keys ...string) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := map[string]string{}
	if len(keys) == 0 {
		for key, value := range s.settings {
			result[key] = value
		}
		return result, nil
	}
	for _, key := range keys {
		if value, ok := s.settings[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (s *MemoryStore) UpsertSettings(values map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, value := range values {
		s.settings[key] = value
	}
	return nil
}
