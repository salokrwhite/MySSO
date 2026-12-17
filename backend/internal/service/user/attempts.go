package user

import (
	"mysso/backend/internal/service/common/authutil"
)

type userAttemptAuditContext = authutil.AttemptContext

func (s *UserService) attemptGuard() authutil.AttemptGuard {
	var riskHandler authutil.AttemptRiskHandler
	if s.risk != nil {
		riskHandler = s.risk
	}
	var auditor authutil.AttemptAuditor
	if s.audit != nil {
		auditor = s.audit
	}
	return authutil.AttemptGuard{
		AuditPrefix:  "user",
		ApplyBackoff: false,
		Risk:         riskHandler,
		Audit:        auditor,
	}
}

func (s *UserService) checkUserAttempt(ctx userAttemptAuditContext) error {
	return s.attemptGuard().Check(ctx)
}

func (s *UserService) resetUserAttempt(ctx userAttemptAuditContext) {
	s.attemptGuard().Reset(ctx)
}

func (s *UserService) failUserAttempt(ctx userAttemptAuditContext, reason string) error {
	return s.attemptGuard().Fail(ctx, reason)
}

func (s *UserService) auditUserAttempt(ctx userAttemptAuditContext, outcome, reason string) {
	s.attemptGuard().RecordAudit(ctx, outcome, reason)
}
