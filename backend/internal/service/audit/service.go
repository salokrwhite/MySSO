package audit

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
)

type AuditService struct {
	deps *deps.Deps
}

type Service = AuditService

func New(dependencies *deps.Deps) *Service {
	return &AuditService{deps: dependencies}
}

func (s *AuditService) Record(actorID string, role domain.Role, action, targetID string, detail map[string]any) {
	s.record(domain.AuditLog{
		ID:        uuid.NewString(),
		Category:  domain.AuditLogCategoryAudit,
		Scope:     domain.AuditLogScopePlatform,
		ActorID:   actorID,
		ActorRole: role,
		Action:    action,
		TargetID:  targetID,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	})
}

// RecordUserAudit writes a single event that is visible in both the platform audit
// log and the subject user's operation log.
func (s *AuditService) RecordUserAudit(actorID string, role domain.Role, subjectUserID, action, targetID string, detail map[string]any) {
	s.RecordUserAuditAt(actorID, role, subjectUserID, action, targetID, time.Now().UTC(), func() map[string]any {
		return detail
	})
}

func (s *AuditService) RecordUserAuditAt(actorID string, role domain.Role, subjectUserID, action, targetID string, createdAt time.Time, buildDetail func() map[string]any) {
	if s == nil || s.deps == nil || s.deps.Store == nil {
		return
	}
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	entry := domain.AuditLog{
		ID:            uuid.NewString(),
		Category:      domain.AuditLogCategoryAudit,
		Scope:         domain.AuditLogScopeUser,
		ActorID:       actorID,
		ActorRole:     role,
		SubjectUserID: strings.TrimSpace(subjectUserID),
		Action:        action,
		TargetID:      targetID,
		CreatedAt:     createdAt,
	}
	s.recordAt(entry, buildDetail)
}

func (s *AuditService) record(entry domain.AuditLog) {
	s.recordAt(entry, nil)
}

func (s *AuditService) recordAt(entry domain.AuditLog, buildDetail func() map[string]any) {
	if s == nil || s.deps == nil || s.deps.Store == nil {
		return
	}
	s.deps.EnqueueAsyncTelemetry(func() {
		if buildDetail != nil {
			entry.Detail = buildDetail()
		}
		s.deps.Store.AppendAudit(entry)
	})
}
