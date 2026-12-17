package consent

import (
	"fmt"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/accesscontrol"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
)

type ConsentService struct {
	deps          *deps.Deps
	audit         *audit.Service
	accessControl *accesscontrol.Service
}

type Service = ConsentService

func New(dependencies *deps.Deps, auditService *audit.Service, accessControlService *accesscontrol.Service) *Service {
	return &ConsentService{deps: dependencies, audit: auditService, accessControl: accessControlService}
}

func (s *ConsentService) ListConsents(userID string) []domain.Consent {
	return s.accessControl.DecorateConsents(userID, s.deps.Store.ListConsentsByUser(userID))
}

func (s *ConsentService) revokeOneConsent(userID string, consent domain.Consent, now time.Time, batch bool) error {
	if err := s.deps.Store.RevokeConsent(consent.ID); err != nil {
		return err
	}
	if consent.ClientID != "" {
		if app, appErr := s.deps.Store.FindAppByClientID(consent.ClientID); appErr == nil {
			_, _ = s.deps.Store.BumpAppUserAccessVersion(app.ID, userID, now)
		}
		if err := s.deps.Store.RevokeRefreshTokensByUserClient(userID, consent.ClientID); err != nil {
			return err
		}
	}
	var auditDetail map[string]any
	opDetail := map[string]any{
		"client_id": consent.ClientID,
		"app_name":  consent.AppName,
		"scopes":    consent.Scopes,
	}
	if batch {
		auditDetail = map[string]any{"batch": true}
		opDetail["batch"] = true
	}
	s.audit.Record(userID, domain.RoleUser, "oauth.consent.revoke", consent.ID, auditDetail)
	s.deps.AppendUserOperationLog(userID, "oauth.consent.revoke", consent.ID, opDetail)
	return nil
}

func (s *ConsentService) RevokeConsent(userID, consentID string) error {
	for _, consent := range s.deps.Store.ListConsentsByUser(userID) {
		if consent.ID == consentID {
			if err := s.revokeOneConsent(userID, consent, time.Now().UTC(), false); err != nil {
				return err
			}
			runtimekv.Default().PublishInvalidation("gateway_user", userID)
			return nil
		}
	}
	return fmt.Errorf("consent not found")
}

func (s *ConsentService) BatchRevokeConsents(userID string, consentIDs []string) error {
	if len(consentIDs) == 0 {
		return fmt.Errorf("no consents selected")
	}
	consentByID := map[string]domain.Consent{}
	for _, consent := range s.deps.Store.ListConsentsByUser(userID) {
		consentByID[consent.ID] = consent
	}
	for _, consentID := range consentIDs {
		if _, ok := consentByID[consentID]; !ok {
			return fmt.Errorf("consent not found")
		}
	}
	now := time.Now().UTC()
	for _, consentID := range consentIDs {
		if err := s.revokeOneConsent(userID, consentByID[consentID], now, true); err != nil {
			return err
		}
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	return nil
}
