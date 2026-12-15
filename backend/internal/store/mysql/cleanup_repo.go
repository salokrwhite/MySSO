package mysql

import "time"

const (
	cleanupBatchSize         = 5000
	cleanupMaxBatchesPerTick = 10
	cleanupBatchPause        = 10 * time.Millisecond
)

func (s *MySQLStore) execBatchedDelete(query string, args ...any) error {
	for i := 0; i < cleanupMaxBatchesPerTick; i++ {
		res, err := s.db.Exec(query, args...)
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil || affected < cleanupBatchSize {
			break
		}
		if i+1 < cleanupMaxBatchesPerTick {
			time.Sleep(cleanupBatchPause)
		}
	}
	return nil
}

func (s *MySQLStore) CleanupRuntimeData(plan CleanupPlan) error {
	statements := []struct {
		query string
		args  []any
	}{
		{query: `DELETE FROM sessions WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM authorization_codes WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM authorization_codes WHERE used = 1 AND expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore.Add(24 * time.Hour)}},
		{query: `DELETE FROM refresh_tokens WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM consents WHERE revoked_at IS NOT NULL AND revoked_at < ? LIMIT 5000`, args: []any{plan.RevokedConsentBefore}},
		{query: `DELETE FROM verification_codes WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM auth_challenges WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM auth_challenges WHERE consumed_at IS NOT NULL AND consumed_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM magic_link_challenges WHERE expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM magic_link_challenges WHERE consumed_at IS NOT NULL AND consumed_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM verification_daily_quotas WHERE day_date < ? LIMIT 5000`, args: []any{plan.ExpiredBefore.Add(-7 * 24 * time.Hour).Format("2006-01-02")}},
		{query: `DELETE FROM ip_blacklist WHERE expires_at IS NOT NULL AND expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore}},
		{query: `DELETE FROM org_email_domains WHERE status = 'pending' AND created_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore.Add(-72 * time.Hour)}},
		{query: `DELETE FROM org_invitations WHERE status = 'pending' AND expires_at < ? LIMIT 5000`, args: []any{plan.ExpiredBefore.Add(-7 * 24 * time.Hour)}},
	}
	if !plan.PasskeyUsageLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM user_operation_logs WHERE action LIKE 'passkey\_usage.%' ESCAPE '\\' AND created_at < ? LIMIT 5000`, args: []any{plan.PasskeyUsageLogBefore}})
	}
	if !plan.EmailSendLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM send_logs WHERE channel = 'email' AND created_at < ? LIMIT 5000`, args: []any{plan.EmailSendLogBefore}})
	}
	if !plan.PhoneSendLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM send_logs WHERE channel = 'sms' AND created_at < ? LIMIT 5000`, args: []any{plan.PhoneSendLogBefore}})
	}
	if !plan.AuditLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM audit_logs WHERE created_at < ? LIMIT 5000`, args: []any{plan.AuditLogBefore}})
	}
	if !plan.DeveloperAccessLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM org_audit_logs WHERE created_at < ? LIMIT 5000`, args: []any{plan.DeveloperAccessLogBefore}})
	}
	if !plan.UserOperationLogBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM user_operation_logs WHERE created_at < ? LIMIT 5000`, args: []any{plan.UserOperationLogBefore}})
	}
	if !plan.LoginHistoryBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM login_history WHERE created_at < ? LIMIT 5000`, args: []any{plan.LoginHistoryBefore}})
	}
	if !plan.RiskEventBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM risk_events WHERE created_at < ? LIMIT 5000`, args: []any{plan.RiskEventBefore}})
	}
	if !plan.UserNotificationBefore.IsZero() {
		statements = append(statements, struct {
			query string
			args  []any
		}{query: `DELETE FROM user_notifications WHERE created_at < ? LIMIT 5000`, args: []any{plan.UserNotificationBefore}})
	}

	for _, stmt := range statements {
		if err := s.execBatchedDelete(stmt.query, stmt.args...); err != nil {
			return err
		}
	}
	return nil
}
