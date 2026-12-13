package auth

import (
	"context"
	"errors"
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"strings"
	"time"
)

type AuthService struct {
	deps     *deps.Deps
	audit    *audit.Service
	settings *settings.Service
	user     interface{ CleanupExpiredDeletionRequests() error }
	risk     *riskservice.Service
}

type Service = AuthService

type deviceBindingContextKey struct{}
type clientRiskContextKey struct{}

var ErrCaptchaRequired = errors.New("captcha is invalid or expired")

func WithDeviceBinding(ctx context.Context, binding settings.DeviceBindingInput) context.Context {
	return context.WithValue(ctx, deviceBindingContextKey{}, binding)
}

func deviceBindingFromContext(ctx context.Context) settings.DeviceBindingInput {
	if ctx == nil {
		return settings.DeviceBindingInput{}
	}
	binding, _ := ctx.Value(deviceBindingContextKey{}).(settings.DeviceBindingInput)
	return settings.DeviceBindingInput{
		KeyID:     strings.TrimSpace(binding.KeyID),
		PublicKey: strings.TrimSpace(binding.PublicKey),
	}
}

func WithClientRisk(ctx context.Context, client riskservice.ClientInfo) context.Context {
	return context.WithValue(ctx, clientRiskContextKey{}, client)
}

func clientRiskFromContext(ctx context.Context) riskservice.ClientInfo {
	if ctx == nil {
		return riskservice.ClientInfo{}
	}
	client, _ := ctx.Value(clientRiskContextKey{}).(riskservice.ClientInfo)
	client.ClientType = strings.TrimSpace(client.ClientType)
	client.UserAgent = strings.TrimSpace(client.UserAgent)
	client.Fingerprint = strings.TrimSpace(client.Fingerprint)
	return client
}

func New(dependencies *deps.Deps, auditService *audit.Service, settingsService *settings.Service, userService interface{ CleanupExpiredDeletionRequests() error }, riskService ...*riskservice.Service) *Service {
	var riskSvc *riskservice.Service
	if len(riskService) > 0 {
		riskSvc = riskService[0]
	}
	return &AuthService{deps: dependencies, audit: auditService, settings: settingsService, user: userService, risk: riskSvc}
}

type PasswordLoginResult struct {
	RequiresMFA                  bool
	RequiresPhoneBinding         bool
	RequiresStepUpVerification   bool
	RequiresMFAEnrollmentSetup   bool
	ChallengeToken               string
	MFAMethod                    string
	MaskedTarget                 string
	PhoneBindingChallengeToken   string
	PhoneBindingReason           string
	StepUpChallengeToken         string
	StepUpMode                   string
	MaskedEmailTarget            string
	MaskedPhoneTarget            string
	MFAEnrollmentChallengeToken  string
	AvailableMFAMethods          []string
	RequiresDeletionConfirmation bool
	DeletionChallengeToken       string
	DeletionScheduledAt          *time.Time
	RiskLevel                    string
	RiskAction                   string
	RiskMessage                  string
	RiskScore                    int
	Session                      domain.Session
	User                         domain.User
}

type RegisterResult struct {
	User                       domain.User
	RequiresPhoneBinding       bool
	PhoneBindingChallengeToken string
	PhoneBindingReason         string
}

func (s *AuthService) CurrentUser(sessionToken string) (domain.User, domain.Session, error) {
	if err := s.user.CleanupExpiredDeletionRequests(); err != nil {
		return domain.User{}, domain.Session{}, err
	}
	session, err := s.deps.Store.GetSession(sessionToken)
	if err != nil || session.ExpiresAt.Before(time.Now().UTC()) {
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	user, err := s.deps.Store.GetUser(session.UserID)
	if err != nil {
		return domain.User{}, domain.Session{}, fmt.Errorf("user not found")
	}
	if !authutil.AllowsAuthenticatedAccess(user) {
		_ = s.deps.Store.DeleteSession(sessionToken)
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	return user, session, nil
}

func shouldMaskPublicVerificationError(err error) bool {
	if err == nil {
		return false
	}
	switch strings.TrimSpace(err.Error()) {
	case "user already exists", "user not found", "phone already bound":
		return true
	default:
		return false
	}
}

func (s *AuthService) Logout(sessionToken string) error {
	session, invalidated, err := InvalidateSessionAuthState(s.deps, sessionToken)
	if err != nil {
		return err
	}
	if invalidated {
		s.audit.Record(session.UserID, session.Role, "auth.logout", session.UserID, map[string]any{
			"transport": "api",
		})
	}
	return nil
}
