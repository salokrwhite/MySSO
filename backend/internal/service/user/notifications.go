package user

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func (s *UserService) CreateNotification(userID, category, notifType, orgID, orgName, title, body, payload string) (domain.UserNotification, error) {
	userID = strings.TrimSpace(userID)
	notifType = strings.TrimSpace(notifType)
	if userID == "" || notifType == "" {
		return domain.UserNotification{}, nil
	}
	if strings.TrimSpace(category) == "" {
		category = "system"
	}
	item := domain.UserNotification{
		ID:        "ntf_" + uuid.NewString(),
		UserID:    userID,
		Category:  strings.TrimSpace(category),
		Type:      notifType,
		OrgID:     strings.TrimSpace(orgID),
		OrgName:   strings.TrimSpace(orgName),
		Title:     strings.TrimSpace(title),
		Body:      strings.TrimSpace(body),
		Payload:   strings.TrimSpace(payload),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.deps.Store.CreateUserNotification(item); err != nil {
		return domain.UserNotification{}, err
	}
	return item, nil
}

func (s *UserService) ListNotifications(userID string, page, pageSize int) ([]domain.UserNotification, int, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return s.deps.Store.ListUserNotifications(userID, pageSize, offset)
}

func (s *UserService) MarkNotificationsRead(userID string, ids []string) error {
	return s.deps.Store.MarkUserNotificationsRead(userID, ids)
}

func (s *UserService) DeleteNotification(userID, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	return s.deps.Store.SoftDeleteUserNotification(userID, id)
}

func (s *UserService) ClearReadNotifications(userID string) (int64, error) {
	return s.deps.Store.SoftDeleteReadUserNotifications(userID)
}
