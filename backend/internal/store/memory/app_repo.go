package memory

import (
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MemoryStore) listApps() []domain.ClientApp {
	s.mu.RLock()
	defer s.mu.RUnlock()
	apps := make([]domain.ClientApp, 0, len(s.apps))
	for _, app := range s.apps {
		app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
		apps = append(apps, app)
	}
	return apps
}

func (s *MemoryStore) ListAppsPaginated(page, pageSize int, statusFilter, nameKeyword, ownerType string) ([]domain.ClientApp, int, error) {
	allApps := s.listApps()
	normalizedStatus := strings.TrimSpace(statusFilter)
	normalizedOwnerType := strings.ToLower(strings.TrimSpace(ownerType))
	keyword := strings.ToLower(strings.TrimSpace(nameKeyword))
	apps := make([]domain.ClientApp, 0, len(allApps))
	for _, app := range allApps {
		if normalizedStatus != "" && normalizedStatus != "all" && string(app.Status) != normalizedStatus {
			continue
		}
		if normalizedOwnerType == "org" && strings.TrimSpace(app.OrgID) == "" {
			continue
		}
		if normalizedOwnerType == "personal" && strings.TrimSpace(app.OrgID) != "" {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(app.Name), keyword) {
			continue
		}
		apps = append(apps, app)
	}
	sort.Slice(apps, func(i, j int) bool {
		return apps[i].CreatedAt.After(apps[j].CreatedAt)
	})
	total := len(apps)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []domain.ClientApp{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return apps[start:end], total, nil
}

func (s *MemoryStore) CountApps(status string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	normalizedStatus := strings.TrimSpace(status)
	if normalizedStatus == "" {
		return len(s.apps), nil
	}

	total := 0
	for _, app := range s.apps {
		if string(app.Status) == normalizedStatus {
			total++
		}
	}
	return total, nil
}

func (s *MemoryStore) CreateApp(app domain.ClientApp) (domain.ClientApp, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalizedSecret, err := normalizeAppClientSecret(app.ClientSecret)
	if err != nil {
		return domain.ClientApp{}, err
	}
	if app.AccessEpoch < 1 {
		app.AccessEpoch = 1
	}
	app.AccessScope = domain.NormalizeAppAccessScope(string(app.AccessScope))
	app.ClientSecret = normalizedSecret
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	s.apps[app.ID] = app
	s.appsByClientID[app.ClientID] = app.ID
	return app, nil
}

func (s *MemoryStore) UpdateApp(app domain.ClientApp) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.apps[app.ID]
	if !ok {
		return ErrNotFound
	}
	normalizedSecret, err := normalizeAppClientSecret(app.ClientSecret)
	if err != nil {
		return err
	}
	if app.AccessEpoch < 1 {
		if existing.AccessEpoch >= 1 {
			app.AccessEpoch = existing.AccessEpoch
		} else {
			app.AccessEpoch = 1
		}
	}
	app.AccessScope = domain.NormalizeAppAccessScope(string(app.AccessScope))
	app.ClientSecret = normalizedSecret
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	if existing.ClientID != app.ClientID {
		delete(s.appsByClientID, existing.ClientID)
	}
	s.apps[app.ID] = app
	s.appsByClientID[app.ClientID] = app.ID
	return nil
}

func (s *MemoryStore) BumpAppsAccessEpoch(appIDs []string, updatedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range appIDs {
		app, ok := s.apps[id]
		if !ok {
			continue
		}
		if app.AccessEpoch < 1 {
			app.AccessEpoch = 1
		}
		app.AccessEpoch++
		app.UpdatedAt = updatedAt
		s.apps[id] = app
	}
	return nil
}

func (s *MemoryStore) FindAllowedGetLogoutClientsByURI(postLogoutURI string) ([]domain.ClientApp, error) {
	trimmed := strings.TrimSpace(postLogoutURI)
	if trimmed == "" {
		return nil, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.ClientApp, 0)
	lowerTarget := strings.ToLower(trimmed)
	for _, app := range s.apps {
		if app.Status != domain.AppApproved || !app.AllowGetSessionLogout {
			continue
		}
		matched := strings.Contains(strings.ToLower(app.FrontChannelLogoutURI), lowerTarget)
		if !matched {
			for _, uri := range app.RedirectURIs {
				if strings.Contains(strings.ToLower(uri), lowerTarget) {
					matched = true
					break
				}
			}
		}
		if !matched {
			for _, uri := range app.PostLogoutRedirectURIs {
				if strings.Contains(strings.ToLower(uri), lowerTarget) {
					matched = true
					break
				}
			}
		}
		if matched {
			app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
			out = append(out, app)
		}
	}
	return out, nil
}

func normalizeAppClientSecret(secret string) (string, error) {
	return store.NormalizeAppClientSecret(secret)
}

func (s *MemoryStore) deleteAppCascadeLocked(id, clientID string) {
	delete(s.appsByClientID, clientID)
	delete(s.apps, id)
	delete(s.appGroupBindings, id)

	for dk, d := range s.orgDelegations {
		if d.ResourceType == domain.OrgResourceTypeApp && d.ResourceID == id {
			delete(s.orgDelegations, dk)
		}
	}
	for rk, role := range s.appRoles {
		if role.AppID == id {
			delete(s.appRoleResources, role.ID)
			delete(s.appRoles, rk)
		}
	}
	for rk, res := range s.appResources {
		if res.AppID == id {
			delete(s.appResources, rk)
		}
	}
	for bk, binding := range s.appRoleBindings {
		if binding.AppID == id {
			delete(s.appRoleBindings, bk)
		}
	}
	for k, acl := range s.appUserACLs {
		if acl.AppID == id {
			delete(s.appUserACLs, k)
		}
	}
	for k, ban := range s.appUserBans {
		if ban.AppID == id {
			delete(s.appUserBans, k)
		}
	}
	for k, ver := range s.appUserAccessVersions {
		if ver.AppID == id {
			delete(s.appUserAccessVersions, k)
		}
	}
	for codeValue, code := range s.authCodes {
		if code.ClientID == clientID {
			delete(s.authCodes, codeValue)
		}
	}
	for consentID, consent := range s.consents {
		if consent.ClientID == clientID {
			delete(s.consents, consentID)
		}
	}
	for tokenValue, token := range s.refreshTokens {
		if token.ClientID == clientID {
			delete(s.refreshTokens, tokenValue)
		}
	}
}

func (s *MemoryStore) DeleteApp(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	app, ok := s.apps[id]
	if !ok {
		return ErrNotFound
	}
	s.deleteAppCascadeLocked(id, app.ClientID)

	return nil
}

func (s *MemoryStore) FindAppByClientID(clientID string) (domain.ClientApp, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.appsByClientID[clientID]
	if !ok {
		return domain.ClientApp{}, ErrNotFound
	}
	app := s.apps[id]
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	return app, nil
}

func (s *MemoryStore) GetApp(id string) (domain.ClientApp, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	app, ok := s.apps[id]
	if !ok {
		return domain.ClientApp{}, ErrNotFound
	}
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
	return app, nil
}
