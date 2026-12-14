package auth

import (
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/authutil"
)

type authAttemptAuditContext struct {
	Kind       string
	Identifier string
	IP         string
	DeviceID   string
	User       *domain.User
}

func (s *AuthService) checkAuthAttempt(ctx authAttemptAuditContext) error {
	if err := authutil.DefaultAttemptLimiter.Check(ctx.Identifier, ctx.IP); err != nil {
		return err
	}
	if s.risk != nil {
		return s.risk.CheckAttempt(ctx.Identifier, ctx.IP)
	}
	return nil
}

func (s *AuthService) resetAuthAttempt(ctx authAttemptAuditContext) {
	authutil.DefaultAttemptLimiter.Reset(ctx.Identifier, ctx.IP)
}

func (s *AuthService) failAuthAttempt(ctx authAttemptAuditContext, reason string) error {
	limitErr := authutil.DefaultAttemptLimiter.RecordFailure(ctx.Identifier, ctx.IP)
	if s.risk != nil {
		userID := ""
		if ctx.User != nil {
			userID = ctx.User.ID
		}
		s.risk.RecordFailedAttemptForUser(userID, ctx.Identifier, ctx.IP, ctx.DeviceID, ctx.Kind, reason)
		if delay := s.risk.FailureBackoffDelay(ctx.Identifier, ctx.IP); delay > 0 {
			time.Sleep(delay)
		}
	}
	s.auditAuthAttempt(ctx, "failed", reason)
	return limitErr
}

func (s *AuthService) auditAuthAttempt(ctx authAttemptAuditContext, outcome, reason string) {
	actorID := ""
	actorRole := domain.Role("")
	targetID := authutil.HashValue(ctx.Identifier)
	if ctx.User != nil {
		actorID = ctx.User.ID
		actorRole = ctx.User.Role
		targetID = ctx.User.ID
	}
	s.audit.Record(actorID, actorRole, "auth."+ctx.Kind+"."+outcome, targetID, map[string]any{
		"reason":          reason,
		"identifier_hash": authutil.HashValue(ctx.Identifier),
		"ip":              ctx.IP,
		"device_hash":     authutil.HashValue(ctx.DeviceID),
	})
}
