package memory

import (
	"sort"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
)

func (s *MemoryStore) ListAppsByOwner(ownerID string) []domain.ClientApp {
	s.mu.RLock()
	defer s.mu.RUnlock()
	apps := []domain.ClientApp{}
	for _, app := range s.apps {
		if app.OwnerUserID == ownerID {
			app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
			apps = append(apps, app)
		}
	}
	return apps
}

func (s *MemoryStore) ListApps() []domain.ClientApp {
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
	allApps := s.ListApps()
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
	app.ClientSecret = normalizedSecret
	app.HasClientSecret = strings.TrimSpace(app.ClientSecret) != ""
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
	secret = strings.TrimSpace(secret)
	if secret == "" || security.LooksLikeBcryptHash(secret) {
		return secret, nil
	}
	hashedSecret, err := security.HashPassword(secret)
	if err != nil {
		return "", err
	}
	return hashedSecret, nil
}

func (s *MemoryStore) DeleteApp(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	app, ok := s.apps[id]
	if !ok {
		return ErrNotFound
	}

	delete(s.appsByClientID, app.ClientID)
	delete(s.apps, id)
	delete(s.appGroupBindings, id)

	for codeValue, code := range s.authCodes {
		if code.ClientID == app.ClientID {
			delete(s.authCodes, codeValue)
		}
	}
	for consentID, consent := range s.consents {
		if consent.ClientID == app.ClientID {
			delete(s.consents, consentID)
		}
	}
	for tokenValue, token := range s.refreshTokens {
		if token.ClientID == app.ClientID {
			delete(s.refreshTokens, tokenValue)
		}
	}

	filteredAuditLogs := s.auditLogs[:0]
	for _, log := range s.auditLogs {
		if log.TargetID == id {
			continue
		}
		filteredAuditLogs = append(filteredAuditLogs, log)
	}
	s.auditLogs = filteredAuditLogs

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
