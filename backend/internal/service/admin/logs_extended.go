package admin

import (
	"fmt"

	"mysso/backend/internal/domain"
)

func (s *AdminService) DeleteAllAuditLogs(adminID string) (int64, error) {
	deleted, err := s.deps.Store.DeleteAllAuditLogs()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.audit_log.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) DeleteAllDeveloperAccessLogs(adminID string) (int64, error) {
	deleted, err := s.deps.Store.HardDeleteAllDeveloperAccessLogs()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.org_audit_log.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) DeleteAllEmailSendLogs(adminID string) (int64, error) {
	deleted, err := s.deps.Store.DeleteAllEmailSendLogs()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.email_send_log.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) DeleteAllPhoneSendLogs(adminID string) (int64, error) {
	deleted, err := s.deps.Store.DeleteAllPhoneSendLogs()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.phone_send_log.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) ListAllUserOperationLogsPaginated(page, pageSize int, keyword, action string) ([]domain.AdminUserOperationLogItem, int, error) {
	return s.deps.Store.ListAllUserOperationLogsPaginated(page, pageSize, keyword, action)
}

func (s *AdminService) DeleteUserOperationLogsByIDs(adminID string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no user operation logs selected")
	}
	if err := s.deps.Store.DeleteUserOperationLogsByIDs(ids); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user_operation_log.batch_delete", "", map[string]any{
		"count": len(ids),
	})
	return nil
}

func (s *AdminService) DeleteAllUserOperationLogs(adminID string) (int64, error) {
	deleted, err := s.deps.Store.DeleteAllUserOperationLogs()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user_operation_log.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) ListAllLoginHistoryPaginated(page, pageSize int, keyword, result string) ([]domain.AdminLoginHistoryItem, int, error) {
	return s.deps.Store.ListAllLoginHistoryPaginated(page, pageSize, keyword, result)
}

func (s *AdminService) DeleteLoginHistoryByIDs(adminID string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no login history records selected")
	}
	if err := s.deps.Store.DeleteLoginHistoryByIDs(ids); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.login_history.batch_delete", "", map[string]any{
		"count": len(ids),
	})
	return nil
}

func (s *AdminService) DeleteAllLoginHistory(adminID string) (int64, error) {
	deleted, err := s.deps.Store.DeleteAllLoginHistory()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.login_history.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}

func (s *AdminService) ListAllUserNotificationsPaginated(page, pageSize int, keyword, notifType, status string) ([]domain.AdminUserNotificationItem, int, error) {
	return s.deps.Store.ListAllUserNotificationsPaginated(page, pageSize, keyword, notifType, status)
}

func (s *AdminService) HardDeleteUserNotificationsByIDs(adminID string, ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no notification records selected")
	}
	if err := s.deps.Store.HardDeleteUserNotificationsByIDs(ids); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user_notification.batch_delete", "", map[string]any{
		"count": len(ids),
	})
	return nil
}

func (s *AdminService) HardDeleteAllUserNotifications(adminID string) (int64, error) {
	deleted, err := s.deps.Store.HardDeleteAllUserNotifications()
	if err != nil {
		return 0, err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.user_notification.delete_all", "", map[string]any{
		"deleted": deleted,
	})
	return deleted, nil
}
