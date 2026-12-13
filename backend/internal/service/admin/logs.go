package admin

import (
	"fmt"
	"mysso/backend/internal/domain"
	"strings"
	"time"
)

func (s *AdminService) ListAuditLogs() []domain.AuditLog {
	return s.deps.Store.ListAudit()
}

func (s *AdminService) ListAuditLogsPaginated(page, pageSize int) (AuditLogListResult, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListAuditPaginated(page, pageSize)
	if err != nil {
		return AuditLogListResult{}, err
	}
	return AuditLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *AdminService) ListAppAuditLogs(appID string) []domain.AuditLog {
	return s.deps.Store.ListAuditByTarget(appID)
}

func (s *AdminService) ListEmailSendLogs() []domain.EmailSendLog {
	return s.deps.Store.ListEmailSendLogs()
}

func (s *AdminService) ListPhoneSendLogs() []domain.PhoneSendLog {
	return s.deps.Store.ListPhoneSendLogs()
}

func (s *AdminService) ListPasskeyLogs() AdminPasskeyLogs {
	return AdminPasskeyLogs{
		Passkeys:               s.deps.Store.ListAllPasskeys(),
		RegistrationChallenges: s.deps.Store.ListPasskeyRegistrationChallenges(),
		LoginChallenges:        s.deps.Store.ListPasskeyLoginChallenges(),
		UsageLogs:              s.deps.Store.ListPasskeyUsageLogs(),
	}
}

func (s *AdminService) DeletePasskeyLogs(adminID, table string, recordIDs []string) error {
	if len(recordIDs) == 0 {
		return fmt.Errorf("no passkey records selected")
	}
	targetTable := strings.TrimSpace(table)
	var err error
	var action string
	switch targetTable {
	case "passkeys":
		err = s.deps.Store.DeletePasskeys(recordIDs)
		action = "admin.passkey.passkeys.batch_delete"
	case "passkey_registration_challenges":
		err = s.deps.Store.DeletePasskeyRegistrationChallenges(recordIDs)
		action = "admin.passkey.registration_challenge.batch_delete"
	case "passkey_login_challenges":
		err = s.deps.Store.DeletePasskeyLoginChallenges(recordIDs)
		action = "admin.passkey.login_challenge.batch_delete"
	case "passkey_usage_logs":
		err = s.deps.Store.DeletePasskeyUsageLogs(recordIDs)
		action = "admin.passkey.usage_log.batch_delete"
	default:
		return fmt.Errorf("unsupported passkey table")
	}
	if err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, action, "", map[string]any{
		"table":      targetTable,
		"count":      len(recordIDs),
		"record_ids": recordIDs,
	})
	return nil
}

func (s *AdminService) DeleteEmailSendLogs(adminID string, logIDs []string) error {
	if len(logIDs) == 0 {
		return fmt.Errorf("no email send logs selected")
	}
	if err := s.deps.Store.DeleteEmailSendLogs(logIDs); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.email_send_log.batch_delete", "", map[string]any{
		"count":   len(logIDs),
		"log_ids": logIDs,
	})
	return nil
}

func (s *AdminService) DeletePhoneSendLogs(adminID string, logIDs []string) error {
	if len(logIDs) == 0 {
		return fmt.Errorf("no phone send logs selected")
	}
	if err := s.deps.Store.DeletePhoneSendLogs(logIDs); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.phone_send_log.batch_delete", "", map[string]any{
		"count":   len(logIDs),
		"log_ids": logIDs,
	})
	return nil
}

func (s *AdminService) DeleteAuditLogs(adminID string, logIDs []string) error {
	if len(logIDs) == 0 {
		return fmt.Errorf("no audit logs selected")
	}
	if err := s.deps.Store.DeleteAuditLogs(logIDs); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.audit_log.batch_delete", "", map[string]any{
		"count":   len(logIDs),
		"log_ids": logIDs,
	})
	return nil
}

func (s *AdminService) DeleteAppAuditLogs(adminID, appID string, startAt, endAt *time.Time) (int64, error) {
	if _, err := s.deps.Store.GetApp(appID); err != nil {
		return 0, err
	}
	if startAt == nil || endAt == nil {
		return 0, fmt.Errorf("delete range is required")
	}
	if startAt.After(*endAt) {
		return 0, fmt.Errorf("start time must be before end time")
	}
	deleted, err := s.deps.Store.DeleteAuditLogsByTarget(appID, startAt, endAt)
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.app_audit_log.delete", appID, map[string]any{
		"deleted":  deleted,
		"start_at": startAt,
		"end_at":   endAt,
	})
	return deleted, nil
}
