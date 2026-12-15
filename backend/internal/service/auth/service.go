package auth

import (
	"errors"
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/orgdomain"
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

var ErrCaptchaRequired = errors.New("captcha is invalid or expired")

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
	now := time.Now().UTC()
	session, err := s.deps.Store.GetSession(sessionToken)
	if err != nil || session.ExpiresAt.Before(now) {
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	user, err := s.deps.Store.GetUser(session.UserID)
	if err != nil {
		return domain.User{}, domain.Session{}, fmt.Errorf("user not found")
	}
	if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(now) {
		_ = s.deps.Store.DeleteSession(sessionToken)
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	if !authutil.AllowsAuthenticatedAccess(user) {
		_ = s.deps.Store.DeleteSession(sessionToken)
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	if user.AccountType == domain.AccountTypeManaged {
		if _, _, err := orgdomain.ValidateManagedUserOrgAccess(s.deps.Store, user); err != nil {
			_ = s.deps.Store.DeleteSession(sessionToken)
			return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
		}
		if session.ActiveOrgID != user.HomeOrgID {
			_ = s.deps.Store.UpdateSessionActiveOrg(session.Token, user.HomeOrgID)
			session.ActiveOrgID = user.HomeOrgID
		}
	}
	return user, session, nil
}

func shouldMaskPublicVerificationError(err error) bool {
	if err == nil {
		return false
	}
	switch strings.TrimSpace(err.Error()) {
	case "user already exists",
		"user not found",
		"phone already bound",
		"managed account must sign in via organization login",
		"managed account password must be reset by organization administrator",
		"account has been suspended by administrator":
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
