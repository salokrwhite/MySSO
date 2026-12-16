package auth

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

type SessionView struct {
	SessionID       string             `json:"session_id"`
	UserID          string             `json:"user_id"`
	UserEmail       string             `json:"user_email,omitempty"`
	UserDisplayName string             `json:"user_display_name,omitempty"`
	UserAccountType domain.AccountType `json:"user_account_type,omitempty"`
	Role            domain.Role        `json:"role"`
	ActiveOrgID     string             `json:"active_org_id,omitempty"`
	IPAddress       string             `json:"ip_address,omitempty"`
	UserAgent       string             `json:"user_agent,omitempty"`
	ClientType      string             `json:"client_type,omitempty"`
	ACR             string             `json:"acr,omitempty"`
	AuthenticatedAt time.Time          `json:"authenticated_at"`
	LastSeenAt      *time.Time         `json:"last_seen_at,omitempty"`
	ExpiresAt       time.Time          `json:"expires_at"`
	IsCurrent       bool               `json:"is_current"`
}

func (s *AuthService) sessionIsActive(sess domain.Session, now time.Time) bool {
	if !sess.ExpiresAt.After(now) {
		return false
	}
	if s.settings != nil {
		policy := s.settings.GetSessionPolicy()
		if policy.IdleTimeout > 0 {
			lastActivity := sess.AuthenticatedAt
			if sess.LastSeenAt != nil && !sess.LastSeenAt.IsZero() {
				lastActivity = *sess.LastSeenAt
			}
			if !lastActivity.IsZero() && now.Sub(lastActivity) > policy.IdleTimeout {
				return false
			}
		}
	}
	return true
}

func toSessionView(sess domain.Session, user *domain.User, currentToken string) SessionView {
	view := SessionView{
		SessionID:       sess.EffectiveSessionID(),
		UserID:          sess.UserID,
		Role:            sess.Role,
		ActiveOrgID:     sess.ActiveOrgID,
		IPAddress:       sess.IPAddress,
		UserAgent:       sess.UserAgent,
		ClientType:      sess.ClientType,
		ACR:             sess.ACR,
		AuthenticatedAt: sess.AuthenticatedAt,
		LastSeenAt:      sess.LastSeenAt,
		ExpiresAt:       sess.ExpiresAt,
		IsCurrent:       currentToken != "" && sess.Token == currentToken,
	}
	if user != nil {
		view.UserEmail = user.Email
		view.UserDisplayName = user.DisplayName
		view.UserAccountType = user.AccountType
	}
	return view
}

func (s *AuthService) ListMySessions(userID, currentToken string) ([]SessionView, error) {
	sessions, err := s.deps.Store.ListSessionsByUser(userID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]SessionView, 0, len(sessions))
	for _, sess := range sessions {
		if !s.sessionIsActive(sess, now) {
			continue
		}
		out = append(out, toSessionView(sess, nil, currentToken))
	}
	return out, nil
}

func (s *AuthService) RevokeMySession(userID, currentToken, sessionID string) (bool, error) {
	sess, err := s.deps.Store.GetSessionByID(sessionID)
	if err != nil {
		return false, fmt.Errorf("session not found")
	}
	if sess.UserID != strings.TrimSpace(userID) {
		return false, fmt.Errorf("session not found")
	}
	if err := s.deps.Store.DeleteSession(sess.Token); err != nil {
		return false, err
	}
	runtimekv.Default().PublishInvalidation("session_token", sess.Token)
	runtimekv.Default().PublishUserEvent(sess.UserID, "session_revoked", nil)
	s.audit.Record(userID, sess.Role, "user.session.revoke", sess.EffectiveSessionID(), map[string]any{
		"ip": sess.IPAddress,
	})
	return currentToken != "" && sess.Token == currentToken, nil
}

func (s *AuthService) RevokeMyOtherSessions(userID, currentToken string) error {
	if err := s.deps.Store.DeleteOtherSessions(userID, currentToken); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	runtimekv.Default().PublishUserEvent(userID, "session_revoked", nil)
	s.audit.Record(userID, domain.RoleUser, "user.session.revoke_others", userID, nil)
	return nil
}

func (s *AuthService) ListAdminSessions(page, pageSize int, userID, orgID, ipKeyword, currentToken string) ([]SessionView, int, error) {
	now := time.Now().UTC()
	sessions, total, err := s.deps.Store.ListSessionsPaginated(page, pageSize, userID, orgID, ipKeyword, now)
	if err != nil {
		return nil, 0, err
	}
	activeSessions := make([]domain.Session, 0, len(sessions))
	userIDs := make([]string, 0, len(sessions))
	seenUID := make(map[string]struct{}, len(sessions))
	for _, sess := range sessions {
		if !s.sessionIsActive(sess, now) {
			continue
		}
		activeSessions = append(activeSessions, sess)
		if _, ok := seenUID[sess.UserID]; !ok {
			seenUID[sess.UserID] = struct{}{}
			userIDs = append(userIDs, sess.UserID)
		}
	}
	usersByID, _ := s.deps.Store.GetUsersByIDs(userIDs)
	out := make([]SessionView, 0, len(activeSessions))
	for _, sess := range activeSessions {
		var u *domain.User
		if loaded, ok := usersByID[sess.UserID]; ok {
			copied := loaded
			u = &copied
		}
		out = append(out, toSessionView(sess, u, currentToken))
	}
	return out, total, nil
}

func (s *AuthService) RevokeAdminSession(actorID string, actorIsSuperAdmin bool, sessionID string, isProtectedAdmin ...func(domain.User) bool) error {
	sess, err := s.deps.Store.GetSessionByID(sessionID)
	if err != nil {
		return fmt.Errorf("session not found")
	}
	targetUser, uErr := s.deps.Store.GetUser(sess.UserID)
	if uErr != nil {
		return fmt.Errorf("user not found")
	}
	protected := targetUser.Role == domain.RoleAdmin
	if !protected && len(isProtectedAdmin) > 0 && isProtectedAdmin[0] != nil {
		protected = isProtectedAdmin[0](targetUser)
	}
	if !actorIsSuperAdmin && protected {
		return fmt.Errorf("forbidden: only super administrators can revoke administrator sessions")
	}
	if err := s.deps.Store.DeleteSession(sess.Token); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("session_token", sess.Token)
	runtimekv.Default().PublishUserEvent(sess.UserID, "session_revoked", nil)
	s.audit.Record(actorID, domain.RoleAdmin, "admin.session.revoke", sess.UserID, map[string]any{
		"session_id": sess.EffectiveSessionID(),
		"ip":         sess.IPAddress,
	})
	return nil
}

func (s *AuthService) RevokeAdminUserSessions(actorID string, actorIsSuperAdmin bool, targetUserID string, isProtectedAdmin ...func(domain.User) bool) error {
	targetUser, err := s.deps.Store.GetUser(strings.TrimSpace(targetUserID))
	if err != nil {
		return fmt.Errorf("user not found")
	}
	protected := targetUser.Role == domain.RoleAdmin
	if !protected && len(isProtectedAdmin) > 0 && isProtectedAdmin[0] != nil {
		protected = isProtectedAdmin[0](targetUser)
	}
	if !actorIsSuperAdmin && protected {
		return fmt.Errorf("forbidden: only super administrators can revoke administrator sessions")
	}
	targetUser.AuthVersion++
	if err := s.deps.Store.UpdateUserAndInvalidateAuth(targetUser); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", targetUser.ID)
	runtimekv.Default().PublishUserEvent(targetUser.ID, "auth_invalidated", nil)
	s.audit.Record(actorID, domain.RoleAdmin, "admin.session.revoke_user", targetUser.ID, map[string]any{
		"auth_version": targetUser.AuthVersion,
	})
	return nil
}

func (s *AuthService) ListOrgSessions(orgID string, allowedUserIDs map[string]bool, scopeAll bool, page, pageSize int, ipKeyword, currentToken string) ([]SessionView, int, error) {
	now := time.Now().UTC()
	// Fetch a larger slice if department-scoped filtering is required, otherwise direct pagination.
	fetchPage := page
	fetchSize := pageSize
	if !scopeAll {
		fetchPage = 1
		fetchSize = 100
	}
	sessions, total, err := s.deps.Store.ListSessionsPaginated(fetchPage, fetchSize, "", orgID, ipKeyword, now)
	if err != nil {
		return nil, 0, err
	}
	activeSessions := make([]domain.Session, 0, len(sessions))
	userIDs := make([]string, 0, len(sessions))
	seenUID := make(map[string]struct{}, len(sessions))
	for _, sess := range sessions {
		if !s.sessionIsActive(sess, now) {
			continue
		}
		if !scopeAll && !allowedUserIDs[sess.UserID] {
			continue
		}
		activeSessions = append(activeSessions, sess)
		if _, ok := seenUID[sess.UserID]; !ok {
			seenUID[sess.UserID] = struct{}{}
			userIDs = append(userIDs, sess.UserID)
		}
	}
	usersByID, _ := s.deps.Store.GetUsersByIDs(userIDs)
	filtered := make([]SessionView, 0, len(activeSessions))
	for _, sess := range activeSessions {
		var u *domain.User
		if loaded, ok := usersByID[sess.UserID]; ok {
			copied := loaded
			u = &copied
		}
		filtered = append(filtered, toSessionView(sess, u, currentToken))
	}
	if !scopeAll {
		total = len(filtered)
		if page < 1 {
			page = 1
		}
		if pageSize < 1 {
			pageSize = 20
		}
		start := (page - 1) * pageSize
		if start >= total {
			return []SessionView{}, total, nil
		}
		end := start + pageSize
		if end > total {
			end = total
		}
		return filtered[start:end], total, nil
	}
	return filtered, total, nil
}

// RevokeOrgSession enforces the managed vs personal account boundary:
// - Managed accounts belonging to this org: revoke the entire session.
// - Personal accounts: clear active_org_id only so their personal platform session remains intact.
func (s *AuthService) RevokeOrgSession(org domain.Organization, actorID string, actorIsOwner bool, allowedUserIDs map[string]bool, scopeAll bool, sessionID string, isProtectedOwner ...func(domain.User) bool) (string, error) {
	sess, err := s.deps.Store.GetSessionByID(sessionID)
	if err != nil {
		return "", fmt.Errorf("session not found")
	}
	targetUser, err := s.deps.Store.GetUser(sess.UserID)
	if err != nil {
		return "", fmt.Errorf("session not found")
	}
	isManagedInOrg := targetUser.AccountType == domain.AccountTypeManaged && strings.TrimSpace(targetUser.HomeOrgID) == org.ID
	if sess.ActiveOrgID != org.ID && !isManagedInOrg {
		return "", fmt.Errorf("session does not belong to this organization")
	}
	if !scopeAll && !allowedUserIDs[sess.UserID] {
		return "", fmt.Errorf("forbidden: target user is outside your department scope")
	}
	targetIsOwner := targetUser.ID == org.OwnerUserID
	if !targetIsOwner && len(isProtectedOwner) > 0 && isProtectedOwner[0] != nil {
		targetIsOwner = isProtectedOwner[0](targetUser)
	}
	if targetIsOwner && !actorIsOwner {
		return "", fmt.Errorf("forbidden: cannot revoke organization owner session")
	}
	if isManagedInOrg {
		if err := s.deps.Store.DeleteSession(sess.Token); err != nil {
			return "", err
		}
		_ = s.deps.Store.RevokeRefreshTokensByUserAndOrg(targetUser.ID, org.ID)
		runtimekv.Default().PublishInvalidation("session_token", sess.Token)
		runtimekv.Default().PublishInvalidation("gateway_user", targetUser.ID)
		runtimekv.Default().PublishUserEvent(targetUser.ID, "session_revoked", nil)
		s.audit.Record(actorID, domain.RoleUser, "org.session.revoke", targetUser.ID, map[string]any{
			"org_id":     org.ID,
			"session_id": sess.EffectiveSessionID(),
			"action":     "session_revoked",
		})
		return "session_revoked", nil
	}
	if err := s.deps.Store.UpdateSessionActiveOrg(sess.Token, ""); err != nil {
		return "", err
	}
	_ = s.deps.Store.RevokeRefreshTokensByUserAndOrg(targetUser.ID, org.ID)
	runtimekv.Default().PublishInvalidation("session_token", sess.Token)
	runtimekv.Default().PublishInvalidation("gateway_user", targetUser.ID)
	runtimekv.Default().PublishUserEvent(targetUser.ID, "session_revoked", nil)
	s.audit.Record(actorID, domain.RoleUser, "org.session.clear_context", targetUser.ID, map[string]any{
		"org_id":     org.ID,
		"session_id": sess.EffectiveSessionID(),
		"action":     "org_context_cleared",
	})
	return "org_context_cleared", nil
}

func enforceMaxConcurrentSessions(s *AuthService, userID, keepToken string, maxConcurrent int, now time.Time) {
	if maxConcurrent <= 0 || strings.TrimSpace(userID) == "" {
		return
	}
	sessions, err := s.deps.Store.ListSessionsByUser(userID)
	if err != nil || len(sessions) <= maxConcurrent {
		return
	}
	active := make([]domain.Session, 0, len(sessions))
	for _, sess := range sessions {
		if !sess.ExpiresAt.After(now) {
			_ = s.deps.Store.DeleteSession(sess.Token)
			continue
		}
		active = append(active, sess)
	}
	if len(active) <= maxConcurrent {
		return
	}
	// FIFO: sort oldest authenticated_at first, never evict keepToken
	slices.SortFunc(active, func(a, b domain.Session) int {
		if a.AuthenticatedAt.Before(b.AuthenticatedAt) {
			return -1
		}
		if a.AuthenticatedAt.After(b.AuthenticatedAt) {
			return 1
		}
		return 0
	})
	toRemove := len(active) - maxConcurrent
	removed := 0
	for _, sess := range active {
		if removed >= toRemove {
			break
		}
		if sess.Token == keepToken {
			continue
		}
		if err := s.deps.Store.DeleteSession(sess.Token); err == nil {
			runtimekv.Default().PublishInvalidation("session_token", sess.Token)
			runtimekv.Default().PublishUserEvent(userID, "session_revoked", nil)
			removed++
		}
	}
}
