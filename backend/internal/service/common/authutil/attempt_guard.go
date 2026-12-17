package authutil

import (
	"errors"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

type AttemptContext struct {
	Kind       string
	Identifier string
	IP         string
	DeviceID   string
	User       *domain.User
}

type AttemptRiskHandler interface {
	CheckAttempt(identifier, ip string) error
	RecordFailedAttemptForUser(userID, identifier, ip, deviceID, kind, reason string)
	FailureBackoffDelay(identifier, ip string) time.Duration
}

type AttemptAuditor interface {
	Record(actorID string, role domain.Role, action, targetID string, detail map[string]any)
}

type AttemptGuard struct {
	AuditPrefix  string
	ApplyBackoff bool
	Risk         AttemptRiskHandler
	Audit        AttemptAuditor
}

func (g AttemptGuard) Check(ctx AttemptContext) error {
	if err := DefaultAttemptLimiter.Check(ctx.Identifier, ctx.IP); err != nil {
		return err
	}
	if g.Risk != nil {
		return g.Risk.CheckAttempt(ctx.Identifier, ctx.IP)
	}
	return nil
}

func (g AttemptGuard) Reset(ctx AttemptContext) {
	DefaultAttemptLimiter.Reset(ctx.Identifier, ctx.IP)
}

func (g AttemptGuard) Fail(ctx AttemptContext, reason string) error {
	limitErr := DefaultAttemptLimiter.RecordFailure(ctx.Identifier, ctx.IP)
	if g.Risk != nil {
		userID := ""
		if ctx.User != nil {
			userID = ctx.User.ID
		}
		g.Risk.RecordFailedAttemptForUser(userID, ctx.Identifier, ctx.IP, ctx.DeviceID, ctx.Kind, reason)
		if g.ApplyBackoff {
			if delay := g.Risk.FailureBackoffDelay(ctx.Identifier, ctx.IP); delay > 0 {
				time.Sleep(delay)
			}
		}
	}
	g.RecordAudit(ctx, "failed", reason)
	return limitErr
}

func (g AttemptGuard) RecordAudit(ctx AttemptContext, outcome, reason string) {
	if g.Audit == nil {
		return
	}
	actorID := ""
	actorRole := domain.Role("")
	targetID := HashValue(ctx.Identifier)
	if ctx.User != nil {
		actorID = ctx.User.ID
		actorRole = ctx.User.Role
		targetID = ctx.User.ID
	}
	prefix := strings.TrimSuffix(strings.TrimSpace(g.AuditPrefix), ".")
	action := ctx.Kind + "." + outcome
	if prefix != "" {
		action = prefix + "." + action
	}
	g.Audit.Record(actorID, actorRole, action, targetID, map[string]any{
		"reason":          reason,
		"identifier_hash": HashValue(ctx.Identifier),
		"ip":              ctx.IP,
		"device_hash":     HashValue(ctx.DeviceID),
	})
}

type UserSecurityPolicyStore interface {
	GetUserSecurityPolicy(userID string) (domain.UserSecurityPolicy, error)
	UpsertUserSecurityPolicy(policy domain.UserSecurityPolicy) error
}

func ClearUserSecurityPolicyFlags(st UserSecurityPolicyStore, userID string, clearPhone, clearStepUp, clearMFA, clearPasswordChange bool) error {
	if st == nil {
		return nil
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil
	}
	policy, err := st.GetUserSecurityPolicy(userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	changed := false
	if clearPhone && policy.ForcePhoneBindingNextLogin {
		policy.ForcePhoneBindingNextLogin = false
		changed = true
	}
	if clearStepUp && policy.LoginStepUpMode != "" && policy.LoginStepUpMode != domain.LoginStepUpModeNone {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
		changed = true
	}
	if clearMFA && policy.ForceMFAEnrollmentNextLogin {
		policy.ForceMFAEnrollmentNextLogin = false
		changed = true
	}
	if clearPasswordChange && policy.ForcePasswordChangeNextLogin {
		policy.ForcePasswordChangeNextLogin = false
		changed = true
	}
	if !changed {
		return nil
	}
	if policy.LoginStepUpMode == "" {
		policy.LoginStepUpMode = domain.LoginStepUpModeNone
	}
	now := time.Now().UTC()
	if policy.CreatedAt.IsZero() {
		policy.CreatedAt = now
	}
	policy.UpdatedAt = now
	return st.UpsertUserSecurityPolicy(policy)
}
