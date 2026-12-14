package user

import (
	"time"

	"mysso/backend/internal/store"
)

func (s *UserService) CleanupRuntimeData() error {
	now := time.Now().UTC()

	autoCleanupEnabled := true
	auditDays := 180
	orgAuditDays := 180
	riskDays := 90
	sendDays := 90
	revokedConsentDays := 365
	userNotificationDays := 90
	if s.settings != nil {
		if sys, err := s.settings.GetSystemSettings(); err == nil {
			autoCleanupEnabled = sys.LogAutoCleanupEnabled
			if sys.LogAuditRetentionDays >= 7 {
				auditDays = sys.LogAuditRetentionDays
			}
			if sys.LogOrgAuditRetentionDays >= 7 {
				orgAuditDays = sys.LogOrgAuditRetentionDays
			}
			if sys.LogRiskRetentionDays >= 7 {
				riskDays = sys.LogRiskRetentionDays
			}
			if sys.LogSendRetentionDays >= 7 {
				sendDays = sys.LogSendRetentionDays
			}
			if sys.LogRevokedConsentRetentionDays >= 7 {
				revokedConsentDays = sys.LogRevokedConsentRetentionDays
			}
			if sys.LogUserNotificationRetentionDays >= 7 {
				userNotificationDays = sys.LogUserNotificationRetentionDays
			}
		}
	}

	plan := store.CleanupPlan{
		ExpiredBefore:        now,
		RevokedConsentBefore: now.Add(-time.Duration(revokedConsentDays) * 24 * time.Hour),
	}

	if autoCleanupEnabled {
		effectiveRiskDays := riskDays
		if s.risk != nil {
			if windowDays := s.risk.Config().ScoreWindowDays; windowDays > effectiveRiskDays {
				effectiveRiskDays = windowDays
			}
		}
		auditDuration := time.Duration(auditDays) * 24 * time.Hour
		orgAuditDuration := time.Duration(orgAuditDays) * 24 * time.Hour
		riskDuration := time.Duration(riskDays) * 24 * time.Hour
		sendDuration := time.Duration(sendDays) * 24 * time.Hour
		plan.AuditLogBefore = now.Add(-auditDuration)
		plan.DeveloperAccessLogBefore = now.Add(-orgAuditDuration)
		plan.UserOperationLogBefore = now.Add(-auditDuration)
		plan.LoginHistoryBefore = now.Add(-riskDuration)
		plan.PasskeyUsageLogBefore = now.Add(-riskDuration)
		plan.RiskEventBefore = now.Add(-time.Duration(effectiveRiskDays) * 24 * time.Hour)
		plan.EmailSendLogBefore = now.Add(-sendDuration)
		plan.PhoneSendLogBefore = now.Add(-sendDuration)
		plan.UserNotificationBefore = now.Add(-time.Duration(userNotificationDays) * 24 * time.Hour)
	}
	return s.deps.Store.CleanupRuntimeData(plan)
}
