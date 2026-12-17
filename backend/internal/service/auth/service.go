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
	deps         *deps.Deps
	audit        *audit.Service
	settings     *settings.Service
	user         interface{ CleanupExpiredDeletionRequests() error }
	risk         *riskservice.Service
	sessionCache *sessionAuthCache
}

type Service = AuthService

var ErrCaptchaRequired = errors.New("captcha is invalid or expired")

type CaptchaRequiredError struct {
	Flow    string
	Purpose string
}

func (e *CaptchaRequiredError) Error() string {
	return ErrCaptchaRequired.Error()
}

func (e *CaptchaRequiredError) Unwrap() error {
	return ErrCaptchaRequired
}

func New(dependencies *deps.Deps, auditService *audit.Service, settingsService *settings.Service, userService interface{ CleanupExpiredDeletionRequests() error }, riskService ...*riskservice.Service) *Service {
	var riskSvc *riskservice.Service
	if len(riskService) > 0 {
		riskSvc = riskService[0]
	}
	return &AuthService{
		deps:         dependencies,
		audit:        auditService,
		settings:     settingsService,
		user:         userService,
		risk:         riskSvc,
		sessionCache: newSessionAuthCache(),
	}
}

type PasswordLoginResult struct {
	RequiresMFA                  bool
	RequiresPhoneBinding         bool
	RequiresStepUpVerification   bool
	RequiresPasswordChange       bool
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
	PasswordChangeChallengeToken string
	PasswordChangeReason         string
	PasswordAgeDays              int
	PasswordMaxAgeDays           int
	MFAEnrollmentChallengeToken  string
	AvailableMFAMethods          []string
	RequiresDeletionConfirmation bool
	DeletionChallengeToken       string
	DeletionScheduledAt          *time.Time
	RiskLevel                    string
	RiskAction                   string
	RiskMessage                  string
	RiskScore                    int
	RecoveryCodes                []string
	OIDCQuery                    string
	TargetOrg                    *domain.Organization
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
	sessionToken = strings.TrimSpace(sessionToken)
	if sessionToken == "" {
		return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
	}
	now := time.Now().UTC()
	checkIdleAndTouch := func(sess *domain.Session) bool {
		if !s.sessionIsActive(*sess, now) {
			_ = s.deps.Store.DeleteSession(sessionToken)
			if s.sessionCache != nil {
				s.sessionCache.invalidateToken(sessionToken)
			}
			return false
		}
		lastActivity := sess.AuthenticatedAt
		if sess.LastSeenAt != nil && !sess.LastSeenAt.IsZero() {
			lastActivity = *sess.LastSeenAt
		}
		if lastActivity.IsZero() || now.Sub(lastActivity) >= 60*time.Second {
			t := now
			sess.LastSeenAt = &t
			s.deps.EnqueueAsyncTelemetry(func() {
				_ = s.deps.Store.UpdateSessionLastSeen(sessionToken, t)
			})
		}
		return true
	}
	if s.sessionCache != nil {
		if cachedUser, cachedSess, ok := s.sessionCache.get(sessionToken, now); ok {
			if !checkIdleAndTouch(&cachedSess) {
				return domain.User{}, domain.Session{}, fmt.Errorf("session expired")
			}
			return cachedUser, cachedSess, nil
		}
	}

	load := func() (cachedSessionEntry, error) {
		loadTime := time.Now().UTC()
		session, err := s.deps.Store.GetSession(sessionToken)
		if err != nil || session.ExpiresAt.Before(loadTime) {
			return cachedSessionEntry{}, fmt.Errorf("session expired")
		}
		if !checkIdleAndTouch(&session) {
			return cachedSessionEntry{}, fmt.Errorf("session expired")
		}
		user, err := s.deps.Store.GetUser(session.UserID)
		if err != nil {
			return cachedSessionEntry{}, fmt.Errorf("user not found")
		}
		if user.DeletionScheduledAt != nil && !user.DeletionScheduledAt.After(loadTime) {
			_ = s.deps.Store.DeleteSession(sessionToken)
			return cachedSessionEntry{}, fmt.Errorf("session expired")
		}
		if !authutil.AllowsAuthenticatedAccess(user) {
			_ = s.deps.Store.DeleteSession(sessionToken)
			return cachedSessionEntry{}, fmt.Errorf("session expired")
		}
		if user.AccountType == domain.AccountTypeManaged {
			orgItem, _, err := orgdomain.ValidateManagedUserOrgAccess(s.deps.Store, user)
			if err != nil {
				_ = s.deps.Store.DeleteSession(sessionToken)
				return cachedSessionEntry{}, fmt.Errorf("session expired")
			}
			mfaOK := !orgItem.Settings.RequireMFA || authutil.SessionSatisfiesOrgMFA(s.deps.Store, user, session.ACR)
			loginMethodOK, _ := authutil.SessionSatisfiesOrgLoginPolicy(orgItem.Settings, session.ACR)
			if mfaOK && loginMethodOK {
				if session.ActiveOrgID != user.HomeOrgID {
					_ = s.deps.Store.UpdateSessionActiveOrg(session.Token, user.HomeOrgID)
					session.ActiveOrgID = user.HomeOrgID
				}
			} else if session.ActiveOrgID != "" {
				_ = s.deps.Store.UpdateSessionActiveOrg(session.Token, "")
				session.ActiveOrgID = ""
			}
		}
		return cachedSessionEntry{
			token:    sessionToken,
			loadedAt: loadTime,
			user:     user,
			session:  session,
		}, nil
	}

	if s.sessionCache != nil {
		sh := s.sessionCache.shardFor(sessionToken)
		entry, err := sh.sf.Do(sessionToken, func() (cachedSessionEntry, error) {
			loaded, lErr := load()
			if lErr == nil {
				s.sessionCache.put(sessionToken, loaded.user, loaded.session, loaded.loadedAt)
			}
			return loaded, lErr
		})
		if err != nil {
			s.sessionCache.invalidateToken(sessionToken)
			return domain.User{}, domain.Session{}, err
		}
		return entry.user, entry.session, nil
	}

	entry, err := load()
	if err != nil {
		return domain.User{}, domain.Session{}, err
	}
	return entry.user, entry.session, nil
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
		"account has been suspended by administrator",
		"email is managed by an enterprise organization":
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
