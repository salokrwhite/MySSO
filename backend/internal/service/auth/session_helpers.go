package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/settings"
)

func createLoginSession(dependencies *deps.Deps, auditService *audit.Service, userData domain.User, ip, acr string, binding ...settings.DeviceBindingInput) (domain.Session, domain.User, error) {
	return createLoginSessionWithMeta(dependencies, auditService, userData, ip, acr, "", "", 24*time.Hour, binding...)
}

func createLoginSessionWithMeta(dependencies *deps.Deps, auditService *audit.Service, userData domain.User, ip, acr, userAgent, clientType string, ttl time.Duration, binding ...settings.DeviceBindingInput) (domain.Session, domain.User, error) {
	if !authutil.AllowsAuthenticatedAccess(userData) {
		return domain.Session{}, domain.User{}, fmt.Errorf("user status is %s", userData.Status)
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	now := time.Now().UTC()
	userData.LastLoginAt = &now
	userData.LastDeviceIP = ip
	_ = dependencies.Store.UpdateUserLastLogin(userData.ID, ip, now)

	token := uuid.NewString()
	lastSeen := now
	session := domain.Session{
		Token:           token,
		SessionID:       domain.DeriveSessionID(token),
		UserID:          userData.ID,
		Role:            userData.Role,
		AuthenticatedAt: now,
		LastSeenAt:      &lastSeen,
		IPAddress:       strings.TrimSpace(ip),
		UserAgent:       strings.TrimSpace(userAgent),
		ClientType:      strings.TrimSpace(clientType),
		ACR:             acr,
		ExpiresAt:       now.Add(ttl),
	}
	if len(binding) > 0 {
		session.DeviceKeyID = strings.TrimSpace(binding[0].KeyID)
		session.DevicePublicKey = strings.TrimSpace(binding[0].PublicKey)
	}
	if err := dependencies.Store.CreateSession(session); err != nil {
		return domain.Session{}, domain.User{}, err
	}
	auditService.Record(userData.ID, userData.Role, "user.login", userData.ID, map[string]any{"ip": ip, "acr": acr})
	uid := userData.ID
	dependencies.EnqueueAsyncTelemetry(func() {
		settingsMap, _ := dependencies.Store.GetSettings("site_name", "frontend_base_url", "public_base_url")
		siteName := strings.TrimSpace(settingsMap["site_name"])
		if siteName == "" {
			siteName = "MySSO"
		}
		frontendBaseURL := strings.TrimSpace(settingsMap["frontend_base_url"])
		if frontendBaseURL == "" && dependencies.Cfg != nil {
			frontendBaseURL = strings.TrimSpace(dependencies.Cfg.HTTP.FrontendBase)
		}
		publicBaseURL := strings.TrimSpace(settingsMap["public_base_url"])
		if publicBaseURL == "" && dependencies.Cfg != nil {
			publicBaseURL = strings.TrimSpace(dependencies.Cfg.HTTP.PublicBase)
		}
		dependencies.Store.AppendUserOperationLog(domain.UserOperationLog{
			ID:     uuid.NewString(),
			UserID: uid,
			Action: "user.login",
			TargetID: uid,
			Detail: map[string]any{
				"ip":                ip,
				"acr":               acr,
				"site_name":         siteName,
				"frontend_base_url": frontendBaseURL,
				"public_base_url":   publicBaseURL,
			},
			CreatedAt: now,
		})
	})
	return session, userData, nil
}

func cancelUserDeletion(dependencies *deps.Deps, auditService *audit.Service, userData domain.User, method string) (domain.User, error) {
	if userData.DeletionScheduledAt == nil {
		return userData, nil
	}
	userData.DeletionRequestedAt = nil
	userData.DeletionScheduledAt = nil
	if err := dependencies.Store.UpdateUser(userData); err != nil {
		return domain.User{}, err
	}
	auditService.Record(userData.ID, userData.Role, "user.account.deletion_cancelled", userData.ID, map[string]any{
		"method": method,
	})
	return userData, nil
}
