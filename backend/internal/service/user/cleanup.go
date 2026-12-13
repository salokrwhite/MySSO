package user

import (
	"time"

	"mysso/backend/internal/store"
)

const (
	revokedConsentRetention  = 365 * 24 * time.Hour
	passkeyUsageLogRetention = 180 * 24 * time.Hour
	emailSendLogRetention    = 90 * 24 * time.Hour
	phoneSendLogRetention    = 90 * 24 * time.Hour
	auditLogRetention        = 180 * 24 * time.Hour
	userOperationRetention   = 180 * 24 * time.Hour
	loginHistoryRetention    = 180 * 24 * time.Hour
	riskEventRetention       = 90 * 24 * time.Hour
)

func (s *UserService) CleanupRuntimeData() error {
	now := time.Now().UTC()
	plan := store.CleanupPlan{
		ExpiredBefore:        now,
		RevokedConsentBefore: now.Add(-revokedConsentRetention),
	}

	autoCleanupEnabled := true
	auditDays := 180
	riskDays := 90
	sendDays := 90
	if s.settings != nil {
		if sys, err := s.settings.GetSystemSettings(); err == nil {
			autoCleanupEnabled = sys.LogAutoCleanupEnabled
			if sys.LogAuditRetentionDays >= 7 {
				auditDays = sys.LogAuditRetentionDays
			}
			if sys.LogRiskRetentionDays >= 7 {
				riskDays = sys.LogRiskRetentionDays
			}
			if sys.LogSendRetentionDays >= 7 {
				sendDays = sys.LogSendRetentionDays
			}
		}
	}
	if autoCleanupEnabled {
		effectiveRiskDays := riskDays
		if s.risk != nil {
			if windowDays := s.risk.Config().ScoreWindowDays; windowDays > effectiveRiskDays {
				effectiveRiskDays = windowDays
			}
		}
		auditDuration := time.Duration(auditDays) * 24 * time.Hour
		riskDuration := time.Duration(riskDays) * 24 * time.Hour
		sendDuration := time.Duration(sendDays) * 24 * time.Hour
		plan.AuditLogBefore = now.Add(-auditDuration)
		plan.DeveloperAccessLogBefore = now.Add(-auditDuration)
		plan.UserOperationLogBefore = now.Add(-auditDuration)
		plan.LoginHistoryBefore = now.Add(-riskDuration)
		plan.PasskeyUsageLogBefore = now.Add(-riskDuration)
		plan.RiskEventBefore = now.Add(-time.Duration(effectiveRiskDays) * 24 * time.Hour)
		plan.EmailSendLogBefore = now.Add(-sendDuration)
		plan.PhoneSendLogBefore = now.Add(-sendDuration)
	}
	return s.deps.Store.CleanupRuntimeData(plan)
}
