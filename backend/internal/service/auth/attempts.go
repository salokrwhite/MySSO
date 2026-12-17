package auth

import (
	"mysso/backend/internal/service/common/authutil"
)

type authAttemptAuditContext = authutil.AttemptContext

func (s *AuthService) attemptGuard() authutil.AttemptGuard {
	var riskHandler authutil.AttemptRiskHandler
	if s.risk != nil {
		riskHandler = s.risk
	}
	var auditor authutil.AttemptAuditor
	if s.audit != nil {
		auditor = s.audit
	}
	return authutil.AttemptGuard{
		AuditPrefix:  "auth",
		ApplyBackoff: true,
		Risk:         riskHandler,
		Audit:        auditor,
	}
}

func (s *AuthService) checkAuthAttempt(ctx authAttemptAuditContext) error {
	return s.attemptGuard().Check(ctx)
}

func (s *AuthService) resetAuthAttempt(ctx authAttemptAuditContext) {
	s.attemptGuard().Reset(ctx)
}

func (s *AuthService) failAuthAttempt(ctx authAttemptAuditContext, reason string) error {
	return s.attemptGuard().Fail(ctx, reason)
}

func (s *AuthService) auditAuthAttempt(ctx authAttemptAuditContext, outcome, reason string) {
	s.attemptGuard().RecordAudit(ctx, outcome, reason)
}
