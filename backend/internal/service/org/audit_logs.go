package org

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/rbac"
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
	s.RecordOrgAppUserAuditLog(orgID, actorUserID, actorUserID, action, targetType, targetID, "", "", detail, time.Now().UTC())
}

func (s *Service) RecordOrgAppUserAuditLog(
	orgID, ownerUserID, actorUserID, action, targetType, targetID, appID, userID string,
	detail map[string]any,
	createdAt time.Time,
) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return
	}
	if strings.TrimSpace(ownerUserID) == "" {
		ownerUserID = actorUserID
	}
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_ = s.store.AppendOrgAccessLog(domain.OrgAccessLog{
		ID:          "oal_" + uuid.NewString(),
		OwnerUserID: ownerUserID,
		OrgID:       orgID,
		ActorID:     actorUserID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		AppID:       strings.TrimSpace(appID),
		UserID:      strings.TrimSpace(userID),
		Detail:      detail,
		CreatedAt:   createdAt,
	})
}

func (s *Service) buildOrgAuditLogViews(items []domain.OrgAccessLog) []OrgAuditLogView {
	actorIDs := make([]string, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.ActorID) != "" {
			actorIDs = append(actorIDs, item.ActorID)
		}
	}
	userMap := map[string]domain.User{}
	if len(actorIDs) > 0 {
		if fetched, err := s.store.GetUsersByIDs(dedupeStrings(actorIDs)); err == nil {
			userMap = fetched
		}
	}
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
		if u, ok := userMap[item.ActorID]; ok {
			view.ActorName = u.DisplayName
			view.ActorEmail = u.Email
		}
		views = append(views, view)
	}
	return views
}

func (s *Service) ListOrgAccessLogViews(orgID string, page, pageSize int, filters ...string) ([]OrgAuditLogView, int, error) {
	items, total, err := s.store.ListOrgAccessLogsByOrgPaginated(orgID, false, page, pageSize, filters...)
	if err != nil {
		return nil, 0, err
	}
	return s.buildOrgAuditLogViews(items), total, nil
}

func (s *Service) ListOrgAccessLogViewsForActor(actor rbac.ActorContext, orgID string, page, pageSize int, filters ...string) ([]OrgAuditLogView, int, error) {
	if actor.IsOwnerOrSuper || (rbac.HasPermission(actor.Perms, domain.PermOrgAuditRead) && rbac.EffectiveScopeFor(actor.ScopeMap, domain.PermOrgAuditRead) == domain.RoleDataScopeAll) {
		return s.ListOrgAccessLogViews(orgID, page, pageSize, filters...)
	}
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	// Delegated app managers only see access logs for their delegated apps (including app_user_acl logs).
	keyword := ""
	if len(filters) > 0 {
		keyword = filters[0]
	}
	requestedTargetType := ""
	if len(filters) > 1 {
		requestedTargetType = strings.ToLower(strings.TrimSpace(filters[1]))
	}
	if requestedTargetType != "" && requestedTargetType != "all" && requestedTargetType != "app" && requestedTargetType != "app_user_acl" {
		return []OrgAuditLogView{}, 0, nil
	}
	sqlTargetFilter := "delegated_app"
	if requestedTargetType == "app" || requestedTargetType == "app_user_acl" {
		sqlTargetFilter = requestedTargetType
	}
	raw, _, err := s.store.ListOrgAccessLogsByOrgPaginated(orgID, false, 1, 500, keyword, sqlTargetFilter)
	if err != nil {
		return nil, 0, err
	}
	matched := make([]domain.OrgAccessLog, 0, len(raw))
	for _, item := range raw {
		isDelegatedAppTarget := item.TargetType == "app" && actor.HasDelegatedResource(domain.OrgResourceTypeApp, item.TargetID, domain.OrgDelegationLevelRead)
		isDelegatedAppRelated := item.AppID != "" && actor.HasDelegatedResource(domain.OrgResourceTypeApp, item.AppID, domain.OrgDelegationLevelRead)
		if isDelegatedAppTarget || isDelegatedAppRelated {
			matched = append(matched, item)
		}
	}
	total := len(matched)
	start := (page - 1) * pageSize
	if start >= total {
		return []OrgAuditLogView{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return s.buildOrgAuditLogViews(matched[start:end]), total, nil
}
