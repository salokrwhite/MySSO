package memory

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) AppendAudit(log domain.AuditLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditLogs = append([]domain.AuditLog{log}, s.auditLogs...)
}

func (s *MemoryStore) ListAudit() []domain.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.auditLogs)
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
	total := len(s.auditLogs)
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.AuditLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(s.auditLogs[start:end]), total, nil
}

func (s *MemoryStore) CountAuditLogs() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.auditLogs), nil
}

func (s *MemoryStore) ListAuditByTarget(targetID string) []domain.AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.AuditLog{}
	for _, log := range s.auditLogs {
		if log.TargetID == targetID {
			items = append(items, log)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (s *MemoryStore) ListAuditByTargetPaginated(targetID string, page, pageSize int) ([]domain.AuditLog, int, error) {
	all := s.ListAuditByTarget(targetID)
	total := len(all)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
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

func (s *MemoryStore) ListDeveloperAuditLogsPaginated(actorID string, targetIDs []string, page, pageSize int) ([]domain.AuditLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tSet := make(map[string]struct{}, len(targetIDs))
	for _, tid := range targetIDs {
		tSet[tid] = struct{}{}
	}
	matched := make([]domain.AuditLog, 0)
	for _, log := range s.auditLogs {
		if (actorID != "" && log.ActorID == actorID) || (len(tSet) > 0 && func() bool { _, ok := tSet[log.TargetID]; return ok }()) {
			matched = append(matched, log)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := len(matched)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.AuditLog{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return slices.Clone(matched[start:end]), total, nil
}

func (s *MemoryStore) FilterDeletableDeveloperAuditLogIDs(actorID string, targetIDs, logIDs []string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tSet := make(map[string]struct{}, len(targetIDs))
	for _, tid := range targetIDs {
		tSet[tid] = struct{}{}
	}
	want := make(map[string]struct{}, len(logIDs))
	for _, id := range logIDs {
		want[id] = struct{}{}
	}
	allowed := make([]string, 0, len(logIDs))
	for _, log := range s.auditLogs {
		if _, ok := want[log.ID]; !ok {
			continue
		}
		if (actorID != "" && log.ActorID == actorID) || func() bool { _, ok := tSet[log.TargetID]; return ok }() {
			allowed = append(allowed, log.ID)
		}
	}
	return allowed, nil
}

func (s *MemoryStore) AggregateDeveloperOAuthMetrics(clientIDs []string) (map[string]domain.AppOAuthMetrics, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	type acc struct {
		auth  int
		tok   int
		users map[string]struct{}
	}
	byCID := make(map[string]*acc, len(clientIDs))
	for _, cid := range clientIDs {
		byCID[cid] = &acc{users: map[string]struct{}{}}
	}
	for _, log := range s.auditLogs {
		m := byCID[log.TargetID]
		if m == nil {
			continue
		}
		switch log.Action {
		case "oauth.authorize":
			m.auth++
			if strings.TrimSpace(log.ActorID) != "" {
				m.users[log.ActorID] = struct{}{}
			}
		case "oauth.token":
			if gt, _ := log.Detail["grant_type"].(string); gt == "authorization_code" {
				m.tok++
				if strings.TrimSpace(log.ActorID) != "" {
					m.users[log.ActorID] = struct{}{}
				}
			}
		}
	}
	out := make(map[string]domain.AppOAuthMetrics, len(clientIDs))
	for cid, a := range byCID {
		out[cid] = domain.AppOAuthMetrics{
			AuthorizeCount: a.auth,
			TokenCount:     a.tok,
			ActiveUsers:    len(a.users),
		}
	}
	return out, nil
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

	filtered := s.auditLogs[:0]
	for _, log := range s.auditLogs {
		if _, shouldDelete := idSet[log.ID]; shouldDelete {
			continue
		}
		filtered = append(filtered, log)
	}
	s.auditLogs = filtered
	return nil
}

func (s *MemoryStore) DeleteAuditLogsByTarget(targetID string, startAt, endAt *time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := s.auditLogs[:0]
	var deleted int64
	for _, log := range s.auditLogs {
		if log.TargetID != targetID {
			filtered = append(filtered, log)
			continue
		}
		if startAt != nil && log.CreatedAt.Before(*startAt) {
			filtered = append(filtered, log)
			continue
		}
		if endAt != nil && log.CreatedAt.After(*endAt) {
			filtered = append(filtered, log)
			continue
		}
		deleted++
	}
	s.auditLogs = filtered
	return deleted, nil
}

func (s *MemoryStore) AppendUserOperationLog(log domain.UserOperationLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userOperationLogs = append([]domain.UserOperationLog{log}, s.userOperationLogs...)
}

func (s *MemoryStore) ListUserOperationLogs(userID string, page, pageSize int) ([]domain.UserOperationLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]domain.UserOperationLog, 0)
	for _, log := range s.userOperationLogs {
		if log.UserID == userID {
			filtered = append(filtered, log)
		}
	}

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

func (s *MemoryStore) DeleteUserOperationLogs(userID string, startAt, endAt *time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := s.userOperationLogs[:0]
	var deleted int64
	for _, log := range s.userOperationLogs {
		if log.UserID != userID {
			filtered = append(filtered, log)
			continue
		}
		if startAt != nil && log.CreatedAt.Before(*startAt) {
			filtered = append(filtered, log)
			continue
		}
		if endAt != nil && log.CreatedAt.After(*endAt) {
			filtered = append(filtered, log)
			continue
		}
		deleted++
	}
	s.userOperationLogs = filtered
	return deleted, nil
}

func (s *MemoryStore) AppendEmailSendLog(log domain.EmailSendLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emailSendLogs = append([]domain.EmailSendLog{log}, s.emailSendLogs...)
}

func (s *MemoryStore) ListEmailSendLogs() []domain.EmailSendLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.emailSendLogs)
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
	kw := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]domain.EmailSendLog, 0, len(s.emailSendLogs))
	for _, item := range s.emailSendLogs {
		if kw != "" && !strings.Contains(strings.ToLower(item.TargetEmail), kw) && !strings.Contains(strings.ToLower(item.AccountEmail), kw) {
			continue
		}
		filtered = append(filtered, item)
	}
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

func (s *MemoryStore) ListPhoneSendLogs() []domain.PhoneSendLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.phoneSendLogs)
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
	kw := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]domain.PhoneSendLog, 0, len(s.phoneSendLogs))
	for _, item := range s.phoneSendLogs {
		if kw != "" && !strings.Contains(strings.ToLower(item.TargetPhone), kw) && !strings.Contains(strings.ToLower(item.AccountEmail), kw) {
			continue
		}
		filtered = append(filtered, item)
	}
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
			policies = append(policies, policy)
		}
	}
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
	s.policies[policy.ID] = policy
	return nil
}

func (s *MemoryStore) DeletePolicy(id string) error {
	return s.DeletePolicyByOrg("", id)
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
