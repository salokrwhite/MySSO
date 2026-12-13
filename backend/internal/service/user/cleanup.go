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
	effectiveRiskRetention := riskEventRetention
	if s.risk != nil {
		windowDays := s.risk.Config().ScoreWindowDays
		if windowDays > 90 {
			effectiveRiskRetention = time.Duration(windowDays) * 24 * time.Hour
		}
	}
	return s.deps.Store.CleanupRuntimeData(store.CleanupPlan{
		ExpiredBefore:          now,
		RevokedConsentBefore:   now.Add(-revokedConsentRetention),
		PasskeyUsageLogBefore:  now.Add(-passkeyUsageLogRetention),
		EmailSendLogBefore:     now.Add(-emailSendLogRetention),
		PhoneSendLogBefore:     now.Add(-phoneSendLogRetention),
		AuditLogBefore:         now.Add(-auditLogRetention),
		UserOperationLogBefore: now.Add(-userOperationRetention),
		LoginHistoryBefore:     now.Add(-loginHistoryRetention),
		RiskEventBefore:        now.Add(-effectiveRiskRetention),
	})
}
