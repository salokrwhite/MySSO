package org

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

type OrgAuditLogView struct {
	ID         string         `json:"id"`
	OrgID      string         `json:"org_id"`
	ActorID    string         `json:"actor_id"`
	ActorName  string         `json:"actor_name,omitempty"`
	ActorEmail string         `json:"actor_email,omitempty"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   string         `json:"target_id"`
	Detail     map[string]any `json:"detail,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (s *Service) RecordOrgAuditLog(orgID, actorUserID, action, targetType, targetID string, detail map[string]any) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return
	}
	_ = s.store.AppendDeveloperAccessLog(domain.DeveloperAccessLog{
		ID:          "oal_" + uuid.NewString(),
		OwnerUserID: actorUserID,
		OrgID:       orgID,
		ActorID:     actorUserID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Detail:      detail,
		CreatedAt:   time.Now().UTC(),
	})
}

func (s *Service) ListOrgAccessLogViews(orgID string, page, pageSize int) ([]OrgAuditLogView, int, error) {
	items, total, err := s.store.ListDeveloperAccessLogsByOrgPaginated(orgID, false, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	userCache := make(map[string]domain.User, len(items))
	views := make([]OrgAuditLogView, 0, len(items))
	for _, item := range items {
		view := OrgAuditLogView{
			ID:         item.ID,
			OrgID:      item.OrgID,
			ActorID:    item.ActorID,
			Action:     item.Action,
			TargetType: item.TargetType,
			TargetID:   item.TargetID,
			Detail:     item.Detail,
			CreatedAt:  item.CreatedAt,
		}
		if item.ActorID != "" {
			u, ok := userCache[item.ActorID]
			if !ok {
				if fetched, fetchErr := s.store.GetUser(item.ActorID); fetchErr == nil {
					u = fetched
				}
				userCache[item.ActorID] = u
			}
			view.ActorName = u.DisplayName
			view.ActorEmail = u.Email
		}
		views = append(views, view)
	}
	return views, total, nil
}
