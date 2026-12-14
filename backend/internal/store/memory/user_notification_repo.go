package memory

import (
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) CreateUserNotification(item domain.UserNotification) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if strings.TrimSpace(item.Category) == "" {
		item.Category = "system"
	}
	s.userNotifications = append(s.userNotifications, item)
	return nil
}

func (s *MemoryStore) ListUserNotifications(userID string, limit, offset int) ([]domain.UserNotification, int, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	filtered := make([]domain.UserNotification, 0)
	unread := 0
	for _, n := range s.userNotifications {
		if n.UserID != userID || n.DeletedAt != nil {
			continue
		}
		filtered = append(filtered, n)
		if n.ReadAt == nil {
			unread++
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].ID > filtered[j].ID
		}
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})
	total := len(filtered)
	if offset >= total {
		return []domain.UserNotification{}, total, unread, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return filtered[offset:end], total, unread, nil
}

func (s *MemoryStore) MarkUserNotificationsRead(userID string, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idSet := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			idSet[trimmed] = struct{}{}
		}
	}
	now := time.Now().UTC()
	for i := range s.userNotifications {
		n := &s.userNotifications[i]
		if n.UserID != userID || n.DeletedAt != nil || n.ReadAt != nil {
			continue
		}
		if len(idSet) > 0 {
			if _, ok := idSet[n.ID]; !ok {
				continue
			}
		}
		t := now
		n.ReadAt = &t
	}
	return nil
}

func (s *MemoryStore) SoftDeleteUserNotification(userID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	for i := range s.userNotifications {
		n := &s.userNotifications[i]
		if n.UserID == userID && n.ID == id && n.DeletedAt == nil {
			if n.ReadAt == nil {
				t := now
				n.ReadAt = &t
			}
			t := now
			n.DeletedAt = &t
		}
	}
	return nil
}

func (s *MemoryStore) SoftDeleteReadUserNotifications(userID string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	var affected int64
	for i := range s.userNotifications {
		n := &s.userNotifications[i]
		if n.UserID == userID && n.DeletedAt == nil && n.ReadAt != nil {
			t := now
			n.DeletedAt = &t
			affected++
		}
	}
	return affected, nil
}
