package admin

import (
	"fmt"
	"mysso/backend/internal/domain"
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

func (s *AdminService) ListAppAuditLogsPaginated(appID string, page, pageSize int) (AuditLogListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 200
	}
	items, total, err := s.deps.Store.ListAuditByTargetPaginated(appID, page, pageSize)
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
	res, err := s.ListAppAuditLogsPaginated(appID, 1, 200)
	if err != nil {
		return []domain.AuditLog{}
	}
	return res.Items
}

func (s *AdminService) ListEmailSendLogs() []domain.EmailSendLog {
	return s.deps.Store.ListEmailSendLogs()
}

func (s *AdminService) ListEmailSendLogsPaginated(page, pageSize int, keyword string) ([]domain.EmailSendLog, int, int, int, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListEmailSendLogsPaginated(page, pageSize, keyword)
	return items, total, page, pageSize, err
}

func (s *AdminService) ListPhoneSendLogs() []domain.PhoneSendLog {
	return s.deps.Store.ListPhoneSendLogs()
}

func (s *AdminService) ListPhoneSendLogsPaginated(page, pageSize int, keyword string) ([]domain.PhoneSendLog, int, int, int, error) {
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := s.deps.Store.ListPhoneSendLogsPaginated(page, pageSize, keyword)
	return items, total, page, pageSize, err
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
