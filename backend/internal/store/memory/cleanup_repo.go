package memory

import (
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) CleanupRuntimeData(plan CleanupPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for token, session := range s.sessions {
		if session.ExpiresAt.Before(plan.ExpiredBefore) {
			delete(s.sessions, token)
		}
	}

	for code, item := range s.authCodes {
		if item.ExpiresAt.Before(plan.ExpiredBefore) || (item.Used && item.ExpiresAt.Before(plan.ExpiredBefore.Add(24*time.Hour))) {
			delete(s.authCodes, code)
		}
	}

	for token, item := range s.refreshTokens {
		if item.ExpiresAt.Before(plan.ExpiredBefore) {
			delete(s.refreshTokens, token)
		}
	}

	for id, item := range s.consents {
		if !item.RevokedAt.IsZero() && item.RevokedAt.Before(plan.RevokedConsentBefore) {
			delete(s.consents, id)
		}
	}

	for id, item := range s.emailCodes {
		if item.ExpiresAt.Before(plan.ExpiredBefore) {
			delete(s.emailCodes, id)
		}
	}

	for id, item := range s.smsCodes {
		if item.ExpiresAt.Before(plan.ExpiredBefore) {
			delete(s.smsCodes, id)
		}
	}

	for token, item := range s.authChallenges {
		if item.ExpiresAt.Before(plan.ExpiredBefore) || (item.ConsumedAt != nil && item.ConsumedAt.Before(plan.ExpiredBefore)) {
			delete(s.authChallenges, token)
		}
	}

	for tokenHash, item := range s.magicLinkChallenges {
		if item.ExpiresAt.Before(plan.ExpiredBefore) || (item.ConsumedAt != nil && item.ConsumedAt.Before(plan.ExpiredBefore)) {
			delete(s.magicLinkChallenges, tokenHash)
		}
	}

	pendingDomainCutoff := plan.ExpiredBefore.Add(-72 * time.Hour)
	for domKey, dom := range s.orgEmailDomains {
		if dom.Status == domain.OrgEmailDomainPending && dom.CreatedAt.Before(pendingDomainCutoff) {
			delete(s.orgEmailDomains, domKey)
		}
	}

	pendingInvitationCutoff := plan.ExpiredBefore.Add(-7 * 24 * time.Hour)
	for invKey, inv := range s.orgInvitations {
		if inv.Status == domain.OrgInvitationPending && inv.ExpiresAt.Before(pendingInvitationCutoff) {
			delete(s.orgInvitations, invKey)
		}
	}

	if !plan.PasskeyUsageLogBefore.IsZero() {
		s.passkeyUsageLogs = filterPasskeyUsageLogsByCreatedAt(s.passkeyUsageLogs, plan.PasskeyUsageLogBefore)
	}
	if !plan.EmailSendLogBefore.IsZero() {
		s.emailSendLogs = filterEmailSendLogsByCreatedAt(s.emailSendLogs, plan.EmailSendLogBefore)
	}
	if !plan.PhoneSendLogBefore.IsZero() {
		s.phoneSendLogs = filterPhoneSendLogsByCreatedAt(s.phoneSendLogs, plan.PhoneSendLogBefore)
	}
	if !plan.AuditLogBefore.IsZero() {
		s.auditLogs = filterAuditLogsByCreatedAt(s.auditLogs, plan.AuditLogBefore)
	}
	if !plan.DeveloperAccessLogBefore.IsZero() {
		filtered := s.developerAccessLogs[:0]
		for _, item := range s.developerAccessLogs {
			if !item.CreatedAt.Before(plan.DeveloperAccessLogBefore) {
				filtered = append(filtered, item)
			}
		}
		s.developerAccessLogs = filtered
	}
	if !plan.UserOperationLogBefore.IsZero() {
		s.userOperationLogs = filterUserOperationLogsByCreatedAt(s.userOperationLogs, plan.UserOperationLogBefore)
	}
	if !plan.LoginHistoryBefore.IsZero() {
		filtered := s.loginHistory[:0]
		for _, item := range s.loginHistory {
			if !item.CreatedAt.Before(plan.LoginHistoryBefore) {
				filtered = append(filtered, item)
			}
		}
		s.loginHistory = filtered
	}
	if !plan.RiskEventBefore.IsZero() {
		filtered := s.riskEvents[:0]
		for _, event := range s.riskEvents {
			if !event.CreatedAt.Before(plan.RiskEventBefore) {
				filtered = append(filtered, event)
			}
		}
		s.riskEvents = filtered
	}
	if !plan.UserNotificationBefore.IsZero() {
		filtered := s.userNotifications[:0]
		for _, item := range s.userNotifications {
			if !item.CreatedAt.Before(plan.UserNotificationBefore) {
				filtered = append(filtered, item)
			}
		}
		s.userNotifications = filtered
	}
	for ip, entry := range s.ipBlacklist {
		if entry.ExpiresAt != nil && entry.ExpiresAt.Before(plan.ExpiredBefore) {
			delete(s.ipBlacklist, ip)
		}
	}

	return nil
}

func filterPasskeyUsageLogsByCreatedAt(items []domain.PasskeyUsageLog, cutoff time.Time) []domain.PasskeyUsageLog {
	filtered := make([]domain.PasskeyUsageLog, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func filterEmailSendLogsByCreatedAt(items []domain.EmailSendLog, cutoff time.Time) []domain.EmailSendLog {
	filtered := make([]domain.EmailSendLog, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func filterPhoneSendLogsByCreatedAt(items []domain.PhoneSendLog, cutoff time.Time) []domain.PhoneSendLog {
	filtered := make([]domain.PhoneSendLog, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func filterAuditLogsByCreatedAt(items []domain.AuditLog, cutoff time.Time) []domain.AuditLog {
	filtered := make([]domain.AuditLog, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func filterUserOperationLogsByCreatedAt(items []domain.UserOperationLog, cutoff time.Time) []domain.UserOperationLog {
	filtered := make([]domain.UserOperationLog, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
