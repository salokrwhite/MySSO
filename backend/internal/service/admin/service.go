package admin

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/service/common/scopeutil"
	"strings"
	"sync"
	"time"
)

const dashboardSummaryCacheTTL = 30 * time.Second

type SettingsProvider interface {
	GetPasswordPolicy() passwordpolicy.Policy
	IsTOTPMFAEnabled() bool
	IsPhoneVerificationEnabled() bool
}

type dashboardSummaryCache struct {
	mu       sync.RWMutex
	loadedAt time.Time
	value    DashboardSummary
	sf       runtimekv.SingleFlight[DashboardSummary]
}

type AdminService struct {
	deps      *deps.Deps
	audit     *audit.Service
	settings  SettingsProvider
	gateway   gatewayRuntimeCache
	dashboard dashboardSummaryCache
}

type Service = AdminService

func New(dependencies *deps.Deps, auditService *audit.Service) *Service {
	svc := &AdminService{deps: dependencies, audit: auditService}
	runtimekv.Default().SubscribeInvalidation("gateway_cfg", func(key string) {
		svc.InvalidateGatewayCache(key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_org", func(key string) {
		svc.InvalidateGatewayCache(key)
	})
	runtimekv.Default().SubscribeInvalidation("gateway_all", func(_ string) {
		svc.InvalidateGatewayCache()
	})
	return svc
}

func (s *AdminService) SetSettingsProvider(provider SettingsProvider) {
	s.settings = provider
}

func (s *AdminService) getPasswordPolicy() passwordpolicy.Policy {
	if s.settings != nil {
		return s.settings.GetPasswordPolicy()
	}
	return passwordpolicy.LoadFromStore(s.deps.Store)
}

type CreateUserInput struct {
	Email               string
	DisplayName         string
	Password            string
	ForcePasswordChange bool
	Role                domain.Role
	Status              domain.UserStatus
	FreezeReason        string
	Country             string
	ActorIsSuperAdmin   bool
}

type UpdateUserInput struct {
	Email               string
	DisplayName         string
	Phone               string
	Password            string
	ForcePasswordChange bool
	Role                domain.Role
	Status              domain.UserStatus
	FreezeReason        string
	Country             string
	Gender              *string
	CanCreateOrg        *bool
	ActorIsSuperAdmin   bool
}

type AdminAuthorizedApp struct {
	ID        string
	ClientID  string
	AppName   string
	IconURL   string
	Scopes    []string
	CreatedAt time.Time
	RevokedAt time.Time
}

type UserOperationLogListResult struct {
	Items    []domain.UserOperationLog
	Total    int
	Page     int
	PageSize int
}

type UserListResult struct {
	Items    []domain.User
	Total    int
	Page     int
	PageSize int
}

type DashboardSummary struct {
	TotalUsers   int
	ActiveUsers  int
	PendingApps  int
	ApprovedApps int
	AuditLogs    int
	Policies     int
}

type AppListResult struct {
	Items    []domain.ClientApp
	Total    int
	Page     int
	PageSize int
}

type AuditLogListResult struct {
	Items    []domain.AuditLog
	Total    int
	Page     int
	PageSize int
}

type UserSecurityPolicyView struct {
	ForcePhoneBindingNextLogin   bool     `json:"force_phone_binding_next_login"`
	ForceMFAEnrollmentNextLogin  bool     `json:"force_mfa_enrollment_next_login"`
	ForcePasswordChangeNextLogin bool     `json:"force_password_change_next_login"`
	LoginStepUpMode              string   `json:"login_step_up_mode"`
	HasEmail                     bool     `json:"has_email"`
	HasPhone                     bool     `json:"has_phone"`
	PhoneVerificationEnabled     bool     `json:"phone_verification_enabled"`
	MFAEnabled                   bool     `json:"mfa_enabled"`
	MFAMethod                    string   `json:"mfa_method"`
	AvailableMFAMethods          []string `json:"available_mfa_methods"`
}

type UpdateUserSecurityPolicyInput struct {
	ForcePhoneBindingNextLogin   bool
	ForceMFAEnrollmentNextLogin  bool
	ForcePasswordChangeNextLogin bool
	LoginStepUpMode              domain.LoginStepUpMode
	ActorIsSuperAdmin            bool
}

func (s *AdminService) GetDashboardSummary() (DashboardSummary, error) {
	now := time.Now()
	s.dashboard.mu.RLock()
	if !s.dashboard.loadedAt.IsZero() && now.Sub(s.dashboard.loadedAt) < dashboardSummaryCacheTTL {
		cached := s.dashboard.value
		s.dashboard.mu.RUnlock()
		return cached, nil
	}
	s.dashboard.mu.RUnlock()

	return s.dashboard.sf.Do("summary", func() (DashboardSummary, error) {
		loadTime := time.Now()
		s.dashboard.mu.RLock()
		if !s.dashboard.loadedAt.IsZero() && loadTime.Sub(s.dashboard.loadedAt) < dashboardSummaryCacheTTL {
			cached := s.dashboard.value
			s.dashboard.mu.RUnlock()
			return cached, nil
		}
		s.dashboard.mu.RUnlock()

		totalUsers, err := s.deps.Store.CountUsers("")
		if err != nil {
			return DashboardSummary{}, err
		}
		activeUsers, err := s.deps.Store.CountUsers(string(domain.UserActive))
		if err != nil {
			return DashboardSummary{}, err
		}
		pendingApps, err := s.deps.Store.CountApps(string(domain.AppPending))
		if err != nil {
			return DashboardSummary{}, err
		}
		approvedApps, err := s.deps.Store.CountApps(string(domain.AppApproved))
		if err != nil {
			return DashboardSummary{}, err
		}
		auditLogs, err := s.deps.Store.CountAuditLogs()
		if err != nil {
			return DashboardSummary{}, err
		}
		policies, err := s.deps.Store.CountPolicies()
		if err != nil {
			return DashboardSummary{}, err
		}
		summary := DashboardSummary{
			TotalUsers:   totalUsers,
			ActiveUsers:  activeUsers,
			PendingApps:  pendingApps,
			ApprovedApps: approvedApps,
			AuditLogs:    auditLogs,
			Policies:     policies,
		}
		s.dashboard.mu.Lock()
		s.dashboard.value = summary
		s.dashboard.loadedAt = loadTime
		s.dashboard.mu.Unlock()
		return summary, nil
	})
}

func normalizePagination(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func (s *AdminService) ListGatewayPolicies() []domain.GatewayPolicy {
	return s.deps.Store.ListPolicies()
}

func (s *AdminService) ListScopes() []domain.ScopeDefinition {
	return scopeutil.ListScopeDefinitionsWithFallback(s.deps.Store)
}

func (s *AdminService) UpsertScope(adminID string, input domain.ScopeDefinition) (domain.ScopeDefinition, error) {
	var existing *domain.ScopeDefinition
	current, err := s.deps.Store.GetScope(strings.ToLower(strings.TrimSpace(input.Key)))
	if err == nil {
		existing = &current
	}
	scope, err := scopeutil.NormalizeScopeDefinition(input, existing)
	if err != nil {
		return domain.ScopeDefinition{}, err
	}
	if err := s.deps.Store.UpsertScope(scope); err != nil {
		return domain.ScopeDefinition{}, err
	}
	action := "admin.scope.create"
	if existing != nil {
		action = "admin.scope.update"
	}
	s.audit.Record(adminID, domain.RoleAdmin, action, scope.Key, map[string]any{
		"display_name":         scope.DisplayName,
		"description":          scope.Description,
		"enabled":              scope.Enabled,
		"developer_selectable": scope.DeveloperSelectable,
		"system":               scope.System,
	})
	return scope, nil
}

func (s *AdminService) DeleteScope(adminID, key string) error {
	key = strings.ToLower(strings.TrimSpace(key))
	scope, err := s.deps.Store.GetScope(key)
	if err != nil {
		return err
	}
	if scope.System {
		return fmt.Errorf("system scope cannot be deleted")
	}
	count, err := s.deps.Store.CountAppsByScope(key)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("scope is already assigned to %d app(s)", count)
	}
	if err := s.deps.Store.DeleteScope(key); err != nil {
		return err
	}
	s.audit.Record(adminID, domain.RoleAdmin, "admin.scope.delete", key, map[string]any{
		"display_name": scope.DisplayName,
	})
	return nil
}

func deriveAdminDisplayName(email string) string {
	parts := strings.Split(strings.TrimSpace(email), "@")
	if len(parts) == 0 || parts[0] == "" {
		return "New User"
	}
	return parts[0]
}
