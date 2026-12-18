package memory

import (
	"sort"
	"strings"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) DeleteAllAuditLogs() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	var cleared int64
	for _, log := range s.auditLogs {
		if !isAuditViewLog(log) {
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

func (s *MemoryStore) HardDeleteAllOrgAccessLogs() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := int64(len(s.developerAccessLogs))
	s.developerAccessLogs = nil
	return count, nil
}

func (s *MemoryStore) DeleteAllEmailSendLogs() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := int64(len(s.emailSendLogs))
	s.emailSendLogs = nil
	return count, nil
}

func (s *MemoryStore) DeleteAllPhoneSendLogs() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := int64(len(s.phoneSendLogs))
	s.phoneSendLogs = nil
	return count, nil
}

func matchAdminLogUserKeyword(userID, email, kw string) bool {
	return strings.EqualFold(userID, kw) || (email != "" && strings.HasPrefix(strings.ToLower(email), kw))
}

func (s *MemoryStore) ListAllUserOperationLogsPaginated(page, pageSize int, keyword, action string) ([]domain.AdminUserOperationLogItem, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	act := strings.TrimSpace(action)
	filtered := make([]domain.AdminUserOperationLogItem, 0)
	for _, a := range s.auditLogs {
		if a.SubjectUserID == "" {
			continue
		}
		l := auditLogToUserOperation(a)
		if act != "" && l.Action != act {
			continue
		}
		email := ""
		if u, ok := s.users[l.UserID]; ok {
			email = u.Email
		}
		if kw != "" && !matchAdminLogUserKeyword(l.UserID, email, kw) && !strings.Contains(strings.ToLower(l.Action), kw) && !strings.Contains(strings.ToLower(l.TargetID), kw) {
			continue
		}
		filtered = append(filtered, domain.AdminUserOperationLogItem{UserOperationLog: l, UserEmail: email})
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CreatedAt.After(filtered[j].CreatedAt) })
	total := len(filtered)
	offset := (page - 1) * pageSize
	if offset >= total {
		return []domain.AdminUserOperationLogItem{}, total, nil
	}
	end := offset + pageSize
	if end > total {
		end = total
	}
	return filtered[offset:end], total, nil
}

func (s *MemoryStore) DeleteUserOperationLogsByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	for _, a := range s.auditLogs {
		if _, ok := drop[a.ID]; ok && a.SubjectUserID != "" {
			if a.Category == domain.AuditLogCategoryUserOperation {
				continue
			}
			a.SubjectUserID = ""
			a.Scope = domain.AuditLogScopePlatform
		}
		kept = append(kept, a)
	}
	s.auditLogs = kept
	return nil
}

func (s *MemoryStore) DeleteAllUserOperationLogs() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]domain.AuditLog, 0, len(s.auditLogs))
	var changed int64
	for _, a := range s.auditLogs {
		if a.SubjectUserID == "" {
			kept = append(kept, a)
			continue
		}
		changed++
		if a.Category == domain.AuditLogCategoryUserOperation {
			continue
		}
		a.SubjectUserID = ""
		a.Scope = domain.AuditLogScopePlatform
		kept = append(kept, a)
	}
	s.auditLogs = kept
	return changed, nil
}

func (s *MemoryStore) ListAllLoginHistoryPaginated(page, pageSize int, keyword, result string) ([]domain.AdminLoginHistoryItem, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	resFilter := strings.ToLower(strings.TrimSpace(result))
	filtered := make([]domain.AdminLoginHistoryItem, 0)
	for _, h := range s.loginHistory {
		if resFilter == "success" && !h.Success {
			continue
		}
		if resFilter == "failed" && h.Success {
			continue
		}
		email := ""
		if u, ok := s.users[h.UserID]; ok {
			email = u.Email
		}
		if kw != "" && !matchAdminLogUserKeyword(h.UserID, email, kw) && !strings.Contains(strings.ToLower(h.IPAddress), kw) && !strings.Contains(strings.ToLower(h.IPCity), kw) {
			continue
		}
		filtered = append(filtered, domain.AdminLoginHistoryItem{LoginHistory: h, UserEmail: email})
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CreatedAt.After(filtered[j].CreatedAt) })
	total := len(filtered)
	offset := (page - 1) * pageSize
	if offset >= total {
		return []domain.AdminLoginHistoryItem{}, total, nil
	}
	end := offset + pageSize
	if end > total {
		end = total
	}
	return filtered[offset:end], total, nil
}

func (s *MemoryStore) DeleteLoginHistoryByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	kept := s.loginHistory[:0]
	for _, h := range s.loginHistory {
		if _, ok := drop[h.ID]; !ok {
			kept = append(kept, h)
		}
	}
	s.loginHistory = kept
	return nil
}

func (s *MemoryStore) DeleteAllLoginHistory() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := int64(len(s.loginHistory))
	s.loginHistory = nil
	return count, nil
}

func (s *MemoryStore) ListAllUserNotificationsPaginated(page, pageSize int, keyword, notifType, status string) ([]domain.AdminUserNotificationItem, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	tFilter := strings.TrimSpace(notifType)
	sFilter := strings.ToLower(strings.TrimSpace(status))
	filtered := make([]domain.AdminUserNotificationItem, 0)
	for _, n := range s.userNotifications {
		if tFilter != "" && n.Type != tFilter {
			continue
		}
		if sFilter == "unread" && (n.DeletedAt != nil || n.ReadAt != nil) {
			continue
		}
		if sFilter == "read" && (n.DeletedAt != nil || n.ReadAt == nil) {
			continue
		}
		if sFilter == "deleted" && n.DeletedAt == nil {
			continue
		}
		email := ""
		if u, ok := s.users[n.UserID]; ok {
			email = u.Email
		}
		if kw != "" && !matchAdminLogUserKeyword(n.UserID, email, kw) && !strings.Contains(strings.ToLower(n.OrgName), kw) && !strings.Contains(strings.ToLower(n.Type), kw) {
			continue
		}
		filtered = append(filtered, domain.AdminUserNotificationItem{UserNotification: n, UserEmail: email})
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CreatedAt.After(filtered[j].CreatedAt) })
	total := len(filtered)
	offset := (page - 1) * pageSize
	if offset >= total {
		return []domain.AdminUserNotificationItem{}, total, nil
	}
	end := offset + pageSize
	if end > total {
		end = total
	}
	return filtered[offset:end], total, nil
}

func (s *MemoryStore) HardDeleteUserNotificationsByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	kept := s.userNotifications[:0]
	for _, n := range s.userNotifications {
		if _, ok := drop[n.ID]; !ok {
			kept = append(kept, n)
		}
	}
	s.userNotifications = kept
	return nil
}

func (s *MemoryStore) HardDeleteAllUserNotifications() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := int64(len(s.userNotifications))
	s.userNotifications = nil
	return count, nil
}
