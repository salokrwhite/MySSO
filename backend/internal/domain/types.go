package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
	RoleUser      Role = "user"
)

type UserStatus string

const (
	UserActive  UserStatus = "active"
	UserFrozen  UserStatus = "frozen"
	UserPending UserStatus = "pending"
)

const (
	FreezeSourcePlatform = "platform"
	FreezeSourceOrg      = "org"
)

type OrgCreationAttachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
}

type OrgCreationApplication struct {
	Status        string                  `json:"status"`
	OrgName       string                  `json:"org_name"`
	EntityType    string                  `json:"entity_type"`
	ContactName   string                  `json:"contact_name"`
	ContactInfo   string                  `json:"contact_info"`
	Purpose       string                  `json:"purpose"`
	MaterialNote  string                  `json:"material_note"`
	Attachments   []OrgCreationAttachment `json:"attachments,omitempty"`
	SubmittedAt   time.Time               `json:"submitted_at"`
	ReviewedAt    *time.Time              `json:"reviewed_at,omitempty"`
	ReviewerID    string                  `json:"reviewer_id,omitempty"`
	ReviewComment string                  `json:"review_comment,omitempty"`
}

type UserNotification struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Category  string     `json:"category"`
	Type      string     `json:"type"`
	OrgID     string     `json:"org_id,omitempty"`
	OrgName   string     `json:"org_name,omitempty"`
	Title     string     `json:"title,omitempty"`
	Body      string     `json:"body,omitempty"`
	Payload   string     `json:"payload_json,omitempty"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type AdminUserOperationLogItem struct {
	UserOperationLog
	UserEmail string `json:"user_email,omitempty"`
}

type AdminLoginHistoryItem struct {
	LoginHistory
	UserEmail string `json:"user_email,omitempty"`
}

type AdminUserNotificationItem struct {
	UserNotification
	UserEmail string `json:"user_email,omitempty"`
}

type User struct {
	ID                     string                  `json:"id"`
	Country                string                  `json:"country,omitempty"`
	Gender                 string                  `json:"gender,omitempty"`
	PreferredLocale        string                  `json:"preferred_locale,omitempty"`
	Email                  string                  `json:"email"`
	EmailVerified          bool                    `json:"email_verified"`
	EmailUnverified        bool                    `json:"-"`
	Phone                  string                  `json:"phone"`
	DisplayName            string                  `json:"display_name"`
	AvatarURL              string                  `json:"avatar_url,omitempty"`
	Password               string                  `json:"-"`
	Role                   Role                    `json:"role"`
	AccountType            AccountType             `json:"account_type"`
	HomeOrgID              string                  `json:"home_org_id,omitempty"`
	CanCreateOrg           bool                    `json:"can_create_org"`
	OrgCreationApplication *OrgCreationApplication `json:"org_creation_application,omitempty"`
	Status                 UserStatus              `json:"status"`
	FreezeReason           string                  `json:"freeze_reason,omitempty"`
	FreezeSource           string                  `json:"freeze_source,omitempty"`
	MFAEnabled                bool                    `json:"mfa_enabled"`
	MFAMethod                 string                  `json:"mfa_method,omitempty"`
	MFASecret                 string                  `json:"-"`
	MFARecoveryCodeHashes     []string                `json:"-"`
	MFARecoveryCodesRemaining int                     `json:"mfa_recovery_codes_remaining"`
	TOTPLastStep              int64                   `json:"-"`
	AnnouncementEnabled       bool                    `json:"-"`
	AnnouncementContent    string                  `json:"-"`
	SecurityPolicy         *UserSecurityPolicy     `json:"-"`
	AuthVersion            int                     `json:"-"`
	PasswordChangedAt      *time.Time              `json:"password_changed_at,omitempty"`
	LastLoginAt            *time.Time              `json:"last_login_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	LastDeviceIP        string     `json:"last_device_ip,omitempty"`
	DeletionRequestedAt *time.Time `json:"deletion_requested_at,omitempty"`
	DeletionScheduledAt *time.Time `json:"deletion_scheduled_at,omitempty"`
}

type Passkey struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	Name           string     `json:"name"`
	CredentialID   string     `json:"credential_id"`
	CredentialJSON string     `json:"-"`
	SignCount      uint32     `json:"-"`
	AAGUID         string     `json:"-"`
	Transports     []string   `json:"-"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	LastUsedIP     string     `json:"last_used_ip,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type PasskeyRegistrationChallenge struct {
	Token           string
	UserID          string
	SessionDataJSON string
	ExpiresAt       time.Time
	CreatedAt       time.Time
}

type PasskeyLoginChallenge struct {
	Token           string
	SessionDataJSON string
	ExpiresAt       time.Time
	CreatedAt       time.Time
}

type PasskeyUsageLog struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	PasskeyID     string    `json:"passkey_id"`
	CredentialID  string    `json:"credential_id"`
	EventType     string    `json:"event_type"`
	SourceIP      string    `json:"source_ip"`
	UserAgent     string    `json:"user_agent"`
	Result        string    `json:"result"`
	FailureReason string    `json:"failure_reason"`
	CreatedAt     time.Time `json:"created_at"`
}

type PhoneBindingChallenge struct {
	Token          string
	UserID         string
	TargetOrgID    string
	Reason         string
	ACR            string
	RiskClientJSON string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type LoginStepUpMode string

const (
	LoginStepUpModeNone        LoginStepUpMode = "none"
	LoginStepUpModeEmail       LoginStepUpMode = "email"
	LoginStepUpModeSMS         LoginStepUpMode = "sms"
	LoginStepUpModeEmailAndSMS LoginStepUpMode = "email_and_sms"
)

type UserSecurityPolicy struct {
	UserID                       string          `json:"user_id"`
	ForcePhoneBindingNextLogin   bool            `json:"force_phone_binding_next_login"`
	ForceMFAEnrollmentNextLogin  bool            `json:"force_mfa_enrollment_next_login"`
	ForcePasswordChangeNextLogin bool            `json:"force_password_change_next_login"`
	LoginStepUpMode              LoginStepUpMode `json:"login_step_up_mode"`
	CreatedAt                    time.Time       `json:"created_at"`
	UpdatedAt                    time.Time       `json:"updated_at"`
}

type UserPasswordHistory struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type LoginPasswordChangeChallenge struct {
	Token               string
	UserID              string
	TargetOrgID         string
	ForceOrgMFA         bool
	LoginMethod         string
	ACR                 string
	Reason              string
	PasswordAgeDays     int
	MaxAgeDays          int
	ClientIP            string
	RiskClientJSON      string
	RiskStepUpSatisfied bool
	RiskAssessed        bool
	ExpiresAt           time.Time
	CreatedAt           time.Time
}

type LoginStepUpChallenge struct {
	Token          string
	UserID         string
	TargetOrgID    string
	LoginMethod    string
	ACR            string
	EffectiveMode  LoginStepUpMode
	EmailTarget    string
	PhoneTarget    string
	RiskClientJSON string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type LoginMFAEnrollmentChallenge struct {
	Token               string
	UserID              string
	TargetOrgID         string
	LoginMethod         string
	ACR                 string
	ClientIP            string
	RiskClientJSON      string
	RiskStepUpSatisfied bool
	RiskAssessed        bool
	ExpiresAt           time.Time
	CreatedAt           time.Time
}

type AppStatus string

const (
	AppPending  AppStatus = "pending_review"
	AppApproved AppStatus = "approved"
	AppRejected AppStatus = "rejected"
	AppDisabled AppStatus = "disabled"
)

type AppAccessScope string

const (
	AppAccessScopeAllUsers         AppAccessScope = "all_users"
	AppAccessScopeOrgMembers       AppAccessScope = "org_members"
	AppAccessScopeRestrictedGroups AppAccessScope = "restricted_groups"
)

func NormalizeAppAccessScope(raw string) AppAccessScope {
	switch AppAccessScope(raw) {
	case AppAccessScopeOrgMembers:
		return AppAccessScopeOrgMembers
	case AppAccessScopeRestrictedGroups:
		return AppAccessScopeRestrictedGroups
	default:
		return AppAccessScopeAllUsers
	}
}

type ClientApp struct {
	ID                     string         `json:"id"`
	Name                   string         `json:"name"`
	IconURL                string         `json:"icon_url"`
	OwnerUserID            string         `json:"owner_user_id"`
	OrgID                  string         `json:"org_id"`
	ClientID               string         `json:"client_id"`
	ClientSecret           string         `json:"-"`
	HasClientSecret        bool           `json:"has_client_secret"`
	RedirectURIs           []string       `json:"redirect_uris"`
	PostLogoutRedirectURIs []string       `json:"post_logout_redirect_uris"`
	FrontChannelLogoutURI  string         `json:"frontchannel_logout_uri"`
	AllowGetSessionLogout  bool           `json:"allow_get_session_logout"`
	Scopes                 []string       `json:"scopes"`
	GrantTypes             []string       `json:"grant_types,omitempty"`
	AllowedAudiences       []string       `json:"allowed_audiences,omitempty"`
	Status                 AppStatus      `json:"status"`
	AccessScope            AppAccessScope `json:"access_scope"`
	AccessEpoch            int            `json:"-"`
	Description            string         `json:"description"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	ReviewComment          string         `json:"review_comment,omitempty"`
}

func (a ClientApp) EffectiveGrantTypes() []string {
	if len(a.GrantTypes) == 0 {
		return []string{"authorization_code", "refresh_token"}
	}
	return a.GrantTypes
}

func (a ClientApp) SupportsGrantType(grantType string) bool {
	target := strings.TrimSpace(grantType)
	for _, gt := range a.EffectiveGrantTypes() {
		if gt == target {
			return true
		}
	}
	return false
}

type Session struct {
	Token           string     `json:"token"`
	SessionID       string     `json:"session_id,omitempty"`
	UserID          string     `json:"user_id"`
	Role            Role       `json:"role"`
	ActiveOrgID     string     `json:"active_org_id,omitempty"`
	AuthenticatedAt time.Time  `json:"authenticated_at"`
	LastSeenAt      *time.Time `json:"last_seen_at,omitempty"`
	IPAddress       string     `json:"ip_address,omitempty"`
	UserAgent       string     `json:"user_agent,omitempty"`
	ClientType      string     `json:"client_type,omitempty"`
	ACR             string     `json:"acr,omitempty"`
	DeviceKeyID     string     `json:"device_key_id,omitempty"`
	DevicePublicKey string     `json:"-"`
	ExpiresAt       time.Time  `json:"expires_at"`
}

// DeriveSessionID computes a deterministic opaque identifier from a session token
// so session list APIs never expose the raw bearer cookie token.
func DeriveSessionID(token string) string {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:16])
}

func (s Session) EffectiveSessionID() string {
	if id := strings.TrimSpace(s.SessionID); id != "" {
		return id
	}
	return DeriveSessionID(s.Token)
}

type AuthorizationCode struct {
	Code              string
	UserID            string
	OrgID             string
	ClientID          string
	RedirectURI       string
	Scopes            []string
	CodeChallenge     string
	CodeChallengeMeth string
	Nonce             string
	State             string
	AuthTime          time.Time
	ACR               string
	ExpiresAt         time.Time
	Used              bool
}

type EmailVerificationCode struct {
	ID             string
	Email          string
	Country        string
	Purpose        string
	Code           string
	FailedAttempts int
	ExpiresAt      time.Time
	Consumed       bool
	CreatedAt      time.Time
}

type SMSVerificationCode struct {
	ID             string
	Phone          string
	Purpose        string
	Code           string
	FailedAttempts int
	ExpiresAt      time.Time
	Consumed       bool
	CreatedAt      time.Time
}

type EmailSendLog struct {
	ID           string    `json:"id"`
	TargetEmail  string    `json:"target_email"`
	Content      string    `json:"content"`
	AccountEmail string    `json:"account_email"`
	CreatedAt    time.Time `json:"created_at"`
}

type PhoneSendLog struct {
	ID           string    `json:"id"`
	TargetPhone  string    `json:"target_phone"`
	Content      string    `json:"content"`
	AccountEmail string    `json:"account_email"`
	CreatedAt    time.Time `json:"created_at"`
}

type AuthChallenge struct {
	Token         string
	ChallengeType string
	LookupToken   string
	Status        string
	UserID        string
	Channel       string
	Target        string
	ACR           string
	PayloadJSON   string
	ExpiresAt     time.Time
	ConsumedAt    *time.Time
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}

type MagicLinkStatus string

const (
	MagicLinkStatusPending  MagicLinkStatus = "pending"
	MagicLinkStatusApproved MagicLinkStatus = "approved"
	MagicLinkStatusRejected MagicLinkStatus = "rejected"
	MagicLinkStatusConsumed MagicLinkStatus = "consumed"
)

type MagicLinkChallenge struct {
	ID              string
	TokenHash       string
	PollTokenHash   string
	UserID          string
	Email           string
	TargetOrgID     string
	OIDCQuery       string
	RequestIP       string
	RequestDeviceID string
	RequestUA       string
	VerifyCode      string
	Status          MagicLinkStatus
	ApprovedAt      *time.Time
	ApprovedIP      string
	ExpiresAt       time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time
}

type QRLoginStatus string

const (
	QRLoginStatusPending   QRLoginStatus = "pending"
	QRLoginStatusScanned   QRLoginStatus = "scanned"
	QRLoginStatusConfirmed QRLoginStatus = "confirmed"
	QRLoginStatusCancelled QRLoginStatus = "cancelled"
)

type QRLoginChallenge struct {
	ChallengeToken  string
	ScanToken       string
	Status          QRLoginStatus
	UserID          string
	UserEmail       string
	UserDisplayName string
	UserRole        Role
	SessionToken    string
	FlowResultJSON  string
	PollNonce       string
	IP              string
	UserAgent       string
	DeviceKeyID     string
	DevicePublicKey string
	Fingerprint     string
	ExpiresAt       time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type MFALoginChallenge struct {
	Token          string
	UserID         string
	TargetOrgID    string
	PrimaryACR     string
	Method         string
	Target         string
	RiskClientJSON string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type DeletionLoginChallenge struct {
	Token               string
	UserID              string
	TargetOrgID         string
	ACR                 string
	RiskClientJSON      string
	DeletionScheduledAt time.Time
	ExpiresAt           time.Time
	CreatedAt           time.Time
}

type Consent struct {
	ID                 string     `json:"id"`
	UserID             string     `json:"user_id"`
	ClientID           string     `json:"client_id"`
	AppName            string     `json:"app_name"`
	IconURL            string     `json:"icon_url"`
	Scopes             []string   `json:"scopes"`
	CreatedAt          time.Time  `json:"created_at"`
	RevokedAt          time.Time  `json:"revoked_at,omitempty"`
	AccessStatus       string     `json:"access_status,omitempty"`
	RestrictionReason  string     `json:"restriction_reason,omitempty"`
	RestrictedAt       *time.Time `json:"restricted_at,omitempty"`
	RestrictionExpires *time.Time `json:"expires_at,omitempty"`
}

type RefreshToken struct {
	Token           string     `json:"token"`
	UserID          string     `json:"user_id"`
	OrgID           string     `json:"org_id,omitempty"`
	ClientID        string     `json:"client_id"`
	Scopes          []string   `json:"scopes"`
	AuthTime        time.Time  `json:"auth_time,omitempty"`
	ACR             string     `json:"acr,omitempty"`
	RotatedFrom     string     `json:"rotated_from,omitempty"`
	ReplacedByToken string     `json:"replaced_by_token,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ExpiresAt       time.Time  `json:"expires_at"`
	Revoked         bool       `json:"revoked"`
	RevokedAt       *time.Time `json:"revoked_at,omitempty"`
}

const (
	AuditLogCategoryAudit         = "audit"
	AuditLogCategoryUserOperation = "user_operation"
	AuditLogScopePlatform         = "platform"
	AuditLogScopeUser             = "user"
)

type AuditLog struct {
	ID            string         `json:"id"`
	Category      string         `json:"category,omitempty"`
	Scope         string         `json:"scope,omitempty"`
	ActorID       string         `json:"actor_id"`
	ActorRole     Role           `json:"actor_role"`
	SubjectUserID string         `json:"subject_user_id,omitempty"`
	Action        string         `json:"action"`
	TargetID      string         `json:"target_id"`
	Detail        map[string]any `json:"detail"`
	CreatedAt     time.Time      `json:"created_at"`
}

type UserOperationLog struct {
	ID        string         `json:"id"`
	UserID    string         `json:"user_id"`
	Action    string         `json:"action"`
	TargetID  string         `json:"target_id"`
	Detail    map[string]any `json:"detail"`
	CreatedAt time.Time      `json:"created_at"`
}

type RiskSignal struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Weight   int    `json:"weight"`
	Detail   string `json:"detail,omitempty"`
}

type RiskEvent struct {
	ID                string       `json:"id"`
	UserID            string       `json:"user_id"`
	Email             string       `json:"email,omitempty"`
	DisplayName       string       `json:"display_name,omitempty"`
	EventType         string       `json:"event_type"`
	IdentifierHash    string       `json:"identifier_hash,omitempty"`
	FailureReason     string       `json:"failure_reason,omitempty"`
	RiskScore         int          `json:"risk_score"`
	RiskLevel         string       `json:"risk_level"`
	ActionTaken       string       `json:"action_taken"`
	IPAddress         string       `json:"ip_address"`
	IPCountry         string       `json:"ip_country,omitempty"`
	IPRegion          string       `json:"ip_region,omitempty"`
	IPCity            string       `json:"ip_city,omitempty"`
	DeviceFingerprint string       `json:"device_fingerprint,omitempty"`
	DeviceKeyID       string       `json:"device_key_id,omitempty"`
	ClientType        string       `json:"client_type"`
	UserAgent         string       `json:"user_agent,omitempty"`
	Signals           []RiskSignal `json:"signals,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
}

type RiskAccountSummary struct {
	UserID             string     `json:"user_id"`
	Email              string     `json:"email,omitempty"`
	DisplayName        string     `json:"display_name,omitempty"`
	Role               Role       `json:"role,omitempty"`
	Status             UserStatus `json:"status,omitempty"`
	Phone              string     `json:"phone,omitempty"`
	MFAEnabled         bool       `json:"mfa_enabled"`
	LastLoginAt        *time.Time `json:"last_login_at,omitempty"`
	LastDeviceIP       string     `json:"last_device_ip,omitempty"`
	CreatedAt          time.Time  `json:"created_at,omitempty"`
	ComprehensiveScore int        `json:"comprehensive_score"`
	RiskLevel          string     `json:"risk_level"`
	EventCount         int        `json:"event_count"`
	LoginSuccessCount  int        `json:"login_success_count"`
	LoginFailureCount  int        `json:"login_failure_count"`
	BlockedCount       int        `json:"blocked_count"`
	StepUpCount        int        `json:"step_up_count"`
	CaptchaCount       int        `json:"captcha_count"`
	DeviceCount        int        `json:"device_count"`
	LastEventType      string     `json:"last_event_type,omitempty"`
	LastActionTaken    string     `json:"last_action_taken,omitempty"`
	LastIPAddress      string     `json:"last_ip_address,omitempty"`
	LastIPCountry      string     `json:"last_ip_country,omitempty"`
	LastIPRegion       string     `json:"last_ip_region,omitempty"`
	LastIPCity         string     `json:"last_ip_city,omitempty"`
	LastClientType     string     `json:"last_client_type,omitempty"`
	LastEventAt        *time.Time `json:"last_event_at,omitempty"`
	TrustedUntil       *time.Time `json:"trusted_until,omitempty"`
	MitigatedUntil     *time.Time `json:"mitigated_until,omitempty"`
	FalsePositiveUntil *time.Time `json:"false_positive_until,omitempty"`
	FalsePositiveNote  string     `json:"false_positive_note,omitempty"`
}

type DeviceProfile struct {
	ID                string     `json:"id"`
	UserID            string     `json:"user_id"`
	DeviceFingerprint string     `json:"device_fingerprint"`
	DeviceKeyID       string     `json:"device_key_id,omitempty"`
	ClientType        string     `json:"client_type"`
	FirstIP           string     `json:"first_ip,omitempty"`
	LastIP            string     `json:"last_ip,omitempty"`
	FirstSeenAt       time.Time  `json:"first_seen_at"`
	LastSeenAt        time.Time  `json:"last_seen_at"`
	LastRiskScore     int        `json:"last_risk_score"`
	LastRiskLevel     string     `json:"last_risk_level"`
	BlockedAt         *time.Time `json:"blocked_at,omitempty"`
	TrustedUntil      *time.Time `json:"trusted_until,omitempty"`
	MitigatedUntil    *time.Time `json:"mitigated_until,omitempty"`
	ProfileResetAt    *time.Time `json:"profile_reset_at,omitempty"`
	TrustReason       string     `json:"trust_reason,omitempty"`
	TrustUpdatedBy    string     `json:"trust_updated_by,omitempty"`
}

type LoginHistory struct {
	ID                string    `json:"id"`
	UserID            string    `json:"user_id"`
	IPAddress         string    `json:"ip_address"`
	IPCountry         string    `json:"ip_country,omitempty"`
	IPRegion          string    `json:"ip_region,omitempty"`
	IPCity            string    `json:"ip_city,omitempty"`
	DeviceFingerprint string    `json:"device_fingerprint,omitempty"`
	DeviceKeyID       string    `json:"device_key_id,omitempty"`
	ClientType        string    `json:"client_type"`
	RiskScore         int       `json:"risk_score"`
	RiskLevel         string    `json:"risk_level"`
	Success           bool      `json:"success"`
	CreatedAt         time.Time `json:"created_at"`
}

type IPBlacklistEntry struct {
	ID        string     `json:"id"`
	IPAddress string     `json:"ip_address"`
	Reason    string     `json:"reason"`
	CreatedBy string     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type GatewayPolicy struct {
	ID                string    `json:"id"`
	OrgID             string    `json:"org_id,omitempty"`
	Name              string    `json:"name"`
	Path              string    `json:"path"`
	Method            string    `json:"method"`
	Scopes            []string  `json:"scopes"`
	Claims            []string  `json:"claims"`
	RequiredAudience       string    `json:"required_audience,omitempty"`
	AllowedTokenTypes      string    `json:"allowed_token_types,omitempty"`
	RequiredAppPermissions []string  `json:"required_app_permissions,omitempty"`
	Enabled           bool      `json:"enabled"`
	UpdatedAt         time.Time `json:"updated_at"`
	Description       string    `json:"description"`
}

type APIResource struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"org_id,omitempty"`
	Identifier  string    `json:"identifier"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Scopes      []string  `json:"scopes"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ScopeDefinition struct {
	Key                 string    `json:"key"`
	DisplayName         string    `json:"display_name"`
	Description         string    `json:"description"`
	Enabled             bool      `json:"enabled"`
	DeveloperSelectable bool      `json:"developer_selectable"`
	System              bool      `json:"system"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type OrgGroup struct {
	ID          string    `json:"id"`
	OwnerUserID string    `json:"owner_user_id"`
	OrgID       string    `json:"org_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AppGroupBinding struct {
	AppID     string    `json:"app_id"`
	GroupID   string    `json:"group_id"`
	CreatedAt time.Time `json:"created_at"`
	GroupName string    `json:"group_name,omitempty"`
}

type AppUserACLEffect string

const (
	AppUserACLEffectAllow AppUserACLEffect = "allow"
	AppUserACLEffectDeny  AppUserACLEffect = "deny"
)

type AppUserACL struct {
	AppID     string           `json:"app_id"`
	UserID    string           `json:"user_id"`
	Effect    AppUserACLEffect `json:"effect"`
	Reason    string           `json:"reason"`
	ExpiresAt *time.Time       `json:"expires_at,omitempty"`
	UpdatedBy string           `json:"updated_by,omitempty"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type AppUserBan struct {
	ID        string     `json:"id"`
	AppID     string     `json:"app_id"`
	UserID    string     `json:"user_id"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type AppUserAccessVersion struct {
	AppID     string    `json:"app_id"`
	UserID    string    `json:"user_id"`
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OrgAccessLog struct {
	ID          string         `json:"id"`
	OwnerUserID string         `json:"owner_user_id"`
	OrgID       string         `json:"org_id"`
	ActorID     string         `json:"actor_id"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	AppID       string         `json:"app_id"`
	UserID      string         `json:"user_id"`
	GroupID     string         `json:"group_id"`
	Detail      map[string]any `json:"detail"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}
