package domain

import (
	"strings"
	"time"
)

type AccountType string

const (
	AccountTypePersonal AccountType = "personal"
	AccountTypeManaged  AccountType = "managed"
)

type OrganizationType string

const (
	OrgTypeEnterprise OrganizationType = "enterprise"
)

type OrganizationStatus string

const (
	OrgStatusActive   OrganizationStatus = "active"
	OrgStatusDisabled OrganizationStatus = "disabled"
)

type OrgMemberStatus string

const (
	OrgMemberActive    OrgMemberStatus = "active"
	OrgMemberSuspended OrgMemberStatus = "suspended"
)

type OrgInvitationStatus string

const (
	OrgInvitationPending  OrgInvitationStatus = "pending"
	OrgInvitationAccepted OrgInvitationStatus = "accepted"
	OrgInvitationRevoked  OrgInvitationStatus = "revoked"
	OrgInvitationExpired  OrgInvitationStatus = "expired"
)

type RoleScope string

const (
	RoleScopePlatform RoleScope = "platform"
	RoleScopeOrg      RoleScope = "org"
)

type RoleSubjectType string

const (
	RoleSubjectUser       RoleSubjectType = "user"
	RoleSubjectGroup      RoleSubjectType = "group"
	RoleSubjectDepartment RoleSubjectType = "department"
)

type RoleDataScope string

const (
	RoleDataScopeAll              RoleDataScope = "all"
	RoleDataScopeDepartmentAndSub RoleDataScope = "department_and_sub"
	RoleDataScopeSelf             RoleDataScope = "self"
)

// Platform-level builtin role codes.
const (
	RoleCodePlatformSuperAdmin    = "platform_super_admin"
	RoleCodePlatformSecurityAdmin = "platform_security_admin"
	RoleCodePlatformAppReviewer   = "platform_app_reviewer"
	RoleCodePlatformUserOperator  = "platform_user_operator"
)

// Organization-level builtin role codes.
const (
	RoleCodeOrgOwner     = "org_owner"
	RoleCodeOrgAdmin     = "org_admin"
	RoleCodeOrgDeveloper = "org_developer"
	RoleCodeOrgMember    = "org_member"
)

// Platform permission codes.
const (
	PermPlatformWildcard      = "platform:*"
	PermPlatformDashboardRead = "platform.dashboard:read"
	PermPlatformUsersRead     = "platform.users:read"
	PermPlatformUsersWrite    = "platform.users:write"
	PermPlatformAppsRead      = "platform.apps:read"
	PermPlatformAppsReview    = "platform.apps:review"
	PermPlatformAppsWrite     = "platform.apps:write"
	PermPlatformOrgsRead      = "platform.orgs:read"
	PermPlatformOrgsWrite     = "platform.orgs:write"
	PermPlatformRolesRead     = "platform.roles:read"
	PermPlatformRolesWrite    = "platform.roles:write"
	PermPlatformRiskRead      = "platform.risk:read"
	PermPlatformRiskWrite     = "platform.risk:write"
	PermPlatformAuditRead     = "platform.audit:read"
	PermPlatformAuditWrite    = "platform.audit:write"
	PermPlatformSendLogsRead  = "platform.send_logs:read"
	PermPlatformSendLogsWrite = "platform.send_logs:write"
	PermPlatformGatewayRead   = "platform.gateway:read"
	PermPlatformGatewayWrite  = "platform.gateway:write"
	PermPlatformSettingsRead  = "platform.settings:read"
	PermPlatformSettingsWrite = "platform.settings:write"
)

// Organization permission codes.
const (
	PermOrgWildcard         = "org:*"
	PermOrgOverviewRead     = "org.overview:read"
	PermOrgMembersRead      = "org.members:read"
	PermOrgMembersWrite     = "org.members:write"
	PermOrgDepartmentsRead  = "org.departments:read"
	PermOrgDepartmentsWrite = "org.departments:write"
	PermOrgGroupsRead       = "org.groups:read"
	PermOrgGroupsWrite      = "org.groups:write"
	PermOrgAppsRead         = "org.apps:read"
	PermOrgAppsWrite        = "org.apps:write"
	PermOrgAccessRead       = "org.access:read"
	PermOrgAccessWrite      = "org.access:write"
	PermOrgRolesRead        = "org.roles:read"
	PermOrgRolesWrite       = "org.roles:write"
	PermOrgAuditRead        = "org.audit:read"
	PermOrgGatewayRead      = "org.gateway:read"
	PermOrgGatewayWrite     = "org.gateway:write"
	PermOrgSettingsRead     = "org.settings:read"
	PermOrgSettingsWrite    = "org.settings:write"
)

type OrgSettings struct {
	RequireMFA                          bool     `json:"require_mfa"`
	EnablePasswordLogin                 bool     `json:"enable_password_login"`
	EnableMagicLinkLogin                bool     `json:"enable_magic_link_login"`
	EnablePasskeyLogin                  bool     `json:"enable_passkey_login"`
	EnableQRLogin                       bool     `json:"enable_qr_login"`
	RestrictAppLoginToOrg               bool     `json:"restrict_app_login_to_org"`
	PasswordMaxAgeDays                  int      `json:"password_max_age_days"`
	AllowedEmailDomains                 []string `json:"allowed_email_domains,omitempty"`
	RestrictEmailDomainPlatformRegister bool     `json:"restrict_email_domain_platform_register"`
	LoginIPAllowlist                    string   `json:"login_ip_allowlist,omitempty"`
	LoginTimeWindowEnabled              bool     `json:"login_time_window_enabled"`
	LoginTimeWindowStart                string   `json:"login_time_window_start,omitempty"`
	LoginTimeWindowEnd                  string   `json:"login_time_window_end,omitempty"`
	LoginTimeWindowDays                 string   `json:"login_time_window_days,omitempty"`
	LoginTimeWindowTimezone             string   `json:"login_time_window_timezone,omitempty"`
}

func DefaultOrgSettings() OrgSettings {
	return OrgSettings{
		RequireMFA:            false,
		EnablePasswordLogin:   true,
		EnableMagicLinkLogin:  true,
		EnablePasskeyLogin:    true,
		EnableQRLogin:         false,
		RestrictAppLoginToOrg: false,
	}
}

type Organization struct {
	ID                  string             `json:"id"`
	Slug                string             `json:"slug"`
	Name                string             `json:"name"`
	LogoURL             string             `json:"logo_url"`
	Description         string             `json:"description"`
	OrgType             OrganizationType   `json:"org_type"`
	Status              OrganizationStatus `json:"status"`
	OwnerUserID         string             `json:"owner_user_id"`
	Settings            OrgSettings        `json:"settings"`
	DeletionRequestedAt *time.Time         `json:"deletion_requested_at,omitempty"`
	DeletionScheduledAt *time.Time         `json:"deletion_scheduled_at,omitempty"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
}

type OrgMember struct {
	ID            string          `json:"id"`
	OrgID         string          `json:"org_id"`
	UserID        string          `json:"user_id"`
	Status        OrgMemberStatus `json:"status"`
	EmployeeNo    string          `json:"employee_no"`
	Title         string          `json:"title"`
	JoinedAt      time.Time       `json:"joined_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	Email         string          `json:"email,omitempty"`
	Phone         string          `json:"phone,omitempty"`
	DisplayName   string          `json:"display_name,omitempty"`
	AccountType   AccountType     `json:"account_type,omitempty"`
	UserStatus    UserStatus      `json:"user_status,omitempty"`
	DepartmentIDs   []string        `json:"department_ids,omitempty"`
	RoleIDs         []string        `json:"role_ids,omitempty"`
	RoleNames       []string        `json:"role_names,omitempty"`
	DirectRoleIDs   []string        `json:"direct_role_ids,omitempty"`
	DirectRoleNames []string        `json:"direct_role_names,omitempty"`
}

type OrgInvitation struct {
	ID            string              `json:"id"`
	OrgID         string              `json:"org_id"`
	OrgName       string              `json:"org_name,omitempty"`
	OrgSlug       string              `json:"org_slug,omitempty"`
	OrgLogoURL    string              `json:"org_logo_url,omitempty"`
	Email         string              `json:"email"`
	InviterUserID string              `json:"inviter_user_id"`
	RoleID        string              `json:"role_id"`
	DepartmentID  string              `json:"department_id"`
	Token         string              `json:"token"`
	Status        OrgInvitationStatus `json:"status"`
	ExpiresAt     time.Time           `json:"expires_at"`
	AcceptedAt    *time.Time          `json:"accepted_at,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}

type OrgDepartment struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	ParentID  string    `json:"parent_id"`
	Path      string    `json:"path"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OrgMemberDepartment struct {
	ID           int64     `json:"id"`
	OrgID        string    `json:"org_id"`
	UserID       string    `json:"user_id"`
	DepartmentID string    `json:"department_id"`
	IsPrimary    bool      `json:"is_primary"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrgGroupStats struct {
	GroupID       string `json:"group_id"`
	MemberCount   int    `json:"member_count"`
	ManagedCount  int    `json:"managed_count"`
	PersonalCount int    `json:"personal_count"`
}

type OrgGroupMemberItem struct {
	UserID        string          `json:"user_id"`
	Email         string          `json:"email"`
	Phone         string          `json:"phone,omitempty"`
	DisplayName   string          `json:"display_name"`
	AccountType   AccountType     `json:"account_type"`
	Status        OrgMemberStatus `json:"status"`
	EmployeeNo    string          `json:"employee_no"`
	Title         string          `json:"title"`
	DepartmentIDs []string        `json:"department_ids"`
	AddedAt       time.Time       `json:"added_at"`
}

type OrgGroupMemberSummary struct {
	Total          int `json:"total"`
	ManagedCount   int `json:"managed_count"`
	PersonalCount  int `json:"personal_count"`
	SuspendedCount int `json:"suspended_count"`
}

type OrgGroupMemberFilter struct {
	Page                 int
	PageSize             int
	Keyword              string
	DepartmentID         string
	AccountType          string
	Status               string
	AllowedDepartmentIDs []string
	IncludeSelfUserID    string
}

type OrgGroupResolveItem struct {
	Identifier     string    `json:"identifier"`
	Member         OrgMember `json:"member"`
	AlreadyInGroup bool      `json:"already_in_group"`
}

type RBACRole struct {
	ID          string        `json:"id"`
	Scope       RoleScope     `json:"scope"`
	OrgID       string        `json:"org_id"`
	Code        string        `json:"code"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	IsBuiltin   bool          `json:"is_builtin"`
	DataScope   RoleDataScope `json:"data_scope"`
	Permissions []string      `json:"permissions"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type RoleBinding struct {
	ID          string          `json:"id"`
	Scope       RoleScope       `json:"scope"`
	OrgID       string          `json:"org_id"`
	SubjectType RoleSubjectType `json:"subject_type"`
	SubjectID   string          `json:"subject_id"`
	RoleID      string          `json:"role_id"`
	RoleCode    string          `json:"role_code,omitempty"`
	RoleName    string          `json:"role_name,omitempty"`
	SubjectName string          `json:"subject_name,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type OrgResourceType string

const (
	OrgResourceTypeApp   OrgResourceType = "app"
	OrgResourceTypeGroup OrgResourceType = "group"
)

type OrgDelegationLevel string

const (
	OrgDelegationLevelRead   OrgDelegationLevel = "read"
	OrgDelegationLevelManage OrgDelegationLevel = "manage"
)

type OrgResourceDelegation struct {
	ID              string             `json:"id"`
	OrgID           string             `json:"org_id"`
	ResourceType    OrgResourceType    `json:"resource_type"`
	ResourceID      string             `json:"resource_id"`
	UserID          string             `json:"user_id"`
	PermissionLevel OrgDelegationLevel `json:"permission_level"`
	CreatedBy       string             `json:"created_by,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type UserOrgSummary struct {
	OrgID              string           `json:"org_id"`
	Slug               string           `json:"slug"`
	Name               string           `json:"name"`
	LogoURL            string           `json:"logo_url"`
	OrgType            OrganizationType `json:"org_type"`
	MemberStatus       OrgMemberStatus  `json:"member_status,omitempty"`
	MemberTitle        string           `json:"member_title,omitempty"`
	Roles              []string         `json:"roles"`
	RoleNames          []string         `json:"role_names"`
	Permissions        []string         `json:"permissions"`
	HasDelegatedApps   bool             `json:"has_delegated_apps,omitempty"`
	HasDelegatedGroups bool             `json:"has_delegated_groups,omitempty"`
}

type IdentityOption struct {
	Type               string           `json:"type"` // "personal" | "org" | "platform_admin"
	OrgID              string           `json:"org_id,omitempty"`
	OrgSlug            string           `json:"org_slug,omitempty"`
	Name               string           `json:"name"`
	LogoURL            string           `json:"logo_url,omitempty"`
	OrgType            OrganizationType `json:"org_type,omitempty"`
	Roles              []string         `json:"roles,omitempty"`
	RoleNames          []string         `json:"role_names,omitempty"`
	Permissions        []string         `json:"permissions,omitempty"`
	HasDelegatedApps   bool             `json:"has_delegated_apps,omitempty"`
	HasDelegatedGroups bool             `json:"has_delegated_groups,omitempty"`
	EntryPath          string           `json:"entry_path"`
}

// ExpandDepartmentAndAncestors adds deptID and all surviving ancestor department IDs from its "/" path into dst.
func ExpandDepartmentAndAncestors(deptID string, deptByID map[string]OrgDepartment, dst map[string]struct{}) {
	d, ok := deptByID[deptID]
	if !ok {
		return
	}
	dst[d.ID] = struct{}{}
	if d.Path == "" {
		return
	}
	for _, seg := range strings.Split(strings.Trim(d.Path, "/"), "/") {
		if seg != "" {
			if _, exists := deptByID[seg]; exists {
				dst[seg] = struct{}{}
			}
		}
	}
}
