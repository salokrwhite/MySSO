package store

import (
	"errors"
	"time"

	"mysso/backend/internal/domain"
)

var (
	ErrNotFound                         = errors.New("not found")
	ErrAuthorizationCodeUnavailable     = errors.New("authorization code unavailable")
	ErrAuthorizationCodeRequestMismatch = errors.New("authorization code request mismatch")
	ErrAuthorizationCodePKCEMismatch    = errors.New("authorization code pkce mismatch")
	ErrRefreshTokenClientMismatch       = errors.New("refresh token client mismatch")
	ErrRefreshTokenRevoked              = errors.New("refresh token revoked")
	ErrRefreshTokenReuseDetected        = errors.New("refresh token reuse detected")
	ErrRefreshTokenExpired              = errors.New("refresh token expired")
)

type CleanupPlan struct {
	ExpiredBefore          time.Time
	RevokedConsentBefore   time.Time
	PasskeyUsageLogBefore  time.Time
	EmailSendLogBefore     time.Time
	PhoneSendLogBefore     time.Time
	AuditLogBefore           time.Time
	DeveloperAccessLogBefore time.Time
	UserOperationLogBefore   time.Time
	LoginHistoryBefore       time.Time
	RiskEventBefore          time.Time
	UserNotificationBefore   time.Time
}

type UserStore interface {
	CreateUser(user domain.User) error
	FindUserByEmail(email string) (domain.User, error)
	FindUserByPhone(phone string) (domain.User, error)
	GetUser(id string) (domain.User, error)
	GetUsersByIDs(ids []string) (map[string]domain.User, error)
	ListUsers() []domain.User
	ListUsersPaginated(page, pageSize int, emailKeyword, statusFilter, userID string) ([]domain.User, int, error)
	ListOrgCreationApplications(statusFilter string) ([]domain.User, error)
	CountUsers(statusFilter string) (int, error)
	UpdateUser(user domain.User) error
	UpdateUserLastLogin(userID, ip string, loginAt time.Time) error
	HasOtherActivePlatformAdmin(excludeUserID string) (bool, error)
	UpdateUserAvatar(userID, avatarURL string) error
	UpdateUserAnnouncement(userID string, enabled bool, content string) error
	MarkManagedOrgUsersEmailVerifiedByDomains(orgID string, domains []string) error
	UpdateUserOrgCreationApplication(userID string, canCreateOrg bool, app *domain.OrgCreationApplication) error
	UpdateUserAndInvalidateAuth(user domain.User) error
	DeleteUser(id string) error
	ListUsersPendingDeletion(before time.Time) ([]domain.User, error)
	ListUsersPendingDeletionLimited(before time.Time, limit int) ([]domain.User, error)
	CreateUserNotification(item domain.UserNotification) error
	ListUserNotifications(userID string, limit, offset int) ([]domain.UserNotification, int, int, error)
	MarkUserNotificationsRead(userID string, ids []string) error
	SoftDeleteUserNotification(userID, id string) error
	SoftDeleteReadUserNotifications(userID string) (int64, error)
}

type VerificationStore interface {
	SaveEmailVerificationCode(code domain.EmailVerificationCode) error
	SaveEmailVerificationCodeWithinDailyLimit(code domain.EmailVerificationCode, startAt, endAt time.Time, limit int) (bool, error)
	CountEmailVerificationCodes(email string, startAt, endAt time.Time) (int, error)
	GetEmailVerificationCode(email, purpose, code string) (domain.EmailVerificationCode, error)
	GetLatestEmailVerificationCode(email, purpose string) (domain.EmailVerificationCode, error)
	ConsumeEmailVerificationCode(id string) error
	InvalidateEmailVerificationCodes(email, purpose string) error
	IncrementEmailVerificationCodeAttempt(email, purpose string, maxAttempts int) error
	SaveSMSVerificationCode(code domain.SMSVerificationCode) error
	SaveSMSVerificationCodeWithinDailyLimit(code domain.SMSVerificationCode, startAt, endAt time.Time, limit int) (bool, error)
	CountSMSVerificationCodes(phone string, startAt, endAt time.Time) (int, error)
	GetSMSVerificationCode(phone, purpose, code string) (domain.SMSVerificationCode, error)
	GetLatestSMSVerificationCode(phone, purpose string) (domain.SMSVerificationCode, error)
	ConsumeSMSVerificationCode(id string) error
	InvalidateSMSVerificationCodes(phone, purpose string) error
	IncrementSMSVerificationCodeAttempt(phone, purpose string, maxAttempts int) error
	SaveMFALoginChallenge(challenge domain.MFALoginChallenge) error
	GetMFALoginChallenge(token string) (domain.MFALoginChallenge, error)
	ConsumeMFALoginChallenge(token string, consumedAt time.Time) error
	DeleteMFALoginChallenge(token string) error
	SaveDeletionLoginChallenge(challenge domain.DeletionLoginChallenge) error
	GetDeletionLoginChallenge(token string) (domain.DeletionLoginChallenge, error)
	ConsumeDeletionLoginChallenge(token string, consumedAt time.Time) error
	DeleteDeletionLoginChallenge(token string) error
}

type PasskeyStore interface {
	ListPasskeysByUser(userID string) ([]domain.Passkey, error)
	CountPasskeysByUsers(userIDs []string) (map[string]int, error)
	ListAllPasskeys() []domain.Passkey
	GetPasskeyByID(id string) (domain.Passkey, error)
	GetPasskeyByCredentialID(credentialID string) (domain.Passkey, error)
	CreatePasskey(passkey domain.Passkey) error
	UpdatePasskeyUsage(passkeyID string, signCount uint32, lastUsedAt time.Time, credentialJSON string) error
	DeletePasskey(userID, passkeyID string) error
	DeletePasskeys(ids []string) error
	SavePasskeyRegistrationChallenge(challenge domain.PasskeyRegistrationChallenge) error
	GetPasskeyRegistrationChallenge(token string) (domain.PasskeyRegistrationChallenge, error)
	ConsumePasskeyRegistrationChallenge(token string, consumedAt time.Time) error
	DeletePasskeyRegistrationChallenge(token string) error
	ListPasskeyRegistrationChallenges() []domain.PasskeyRegistrationChallenge
	DeletePasskeyRegistrationChallenges(tokens []string) error
	SavePasskeyLoginChallenge(challenge domain.PasskeyLoginChallenge) error
	GetPasskeyLoginChallenge(token string) (domain.PasskeyLoginChallenge, error)
	ConsumePasskeyLoginChallenge(token string, consumedAt time.Time) error
	DeletePasskeyLoginChallenge(token string) error
	ListPasskeyLoginChallenges() []domain.PasskeyLoginChallenge
	DeletePasskeyLoginChallenges(tokens []string) error
	AppendPasskeyUsageLog(log domain.PasskeyUsageLog) error
	ListPasskeyUsageLogs() []domain.PasskeyUsageLog
	ListPasskeyUsageLogsByUser(userID string) []domain.PasskeyUsageLog
	DeletePasskeyUsageLogs(ids []string) error
}

type PhoneBindingChallengeStore interface {
	SavePhoneBindingChallenge(challenge domain.PhoneBindingChallenge) error
	GetPhoneBindingChallenge(token string) (domain.PhoneBindingChallenge, error)
	ConsumePhoneBindingChallenge(token string, consumedAt time.Time) error
	DeletePhoneBindingChallenge(token string) error
}

type SecurityPolicyStore interface {
	GetUserSecurityPolicy(userID string) (domain.UserSecurityPolicy, error)
	UpsertUserSecurityPolicy(policy domain.UserSecurityPolicy) error
	UpdatePhoneBindingRiskState(userID, mode string, required bool, loginCount int) error
	DeleteUserSecurityPolicy(userID string) error
	SaveLoginStepUpChallenge(challenge domain.LoginStepUpChallenge) error
	GetLoginStepUpChallenge(token string) (domain.LoginStepUpChallenge, error)
	ConsumeLoginStepUpChallenge(token string, consumedAt time.Time) error
	DeleteLoginStepUpChallenge(token string) error
	SaveLoginMFAEnrollmentChallenge(challenge domain.LoginMFAEnrollmentChallenge) error
	GetLoginMFAEnrollmentChallenge(token string) (domain.LoginMFAEnrollmentChallenge, error)
	ConsumeLoginMFAEnrollmentChallenge(token string, consumedAt time.Time) error
	DeleteLoginMFAEnrollmentChallenge(token string) error
}

type SessionStore interface {
	CreateSession(session domain.Session) error
	GetSession(token string) (domain.Session, error)
	UpdateSessionActiveOrg(token, activeOrgID string) error
	ClearSessionsActiveOrgByUser(userID, orgID string) error
	ClearSessionsActiveOrgByOrg(orgID string) error
	DeleteSession(token string) error
	DeleteSessionsByUser(userID string) error
}

type QRLoginStore interface {
	SaveQRLoginChallenge(challenge domain.QRLoginChallenge) error
	GetQRLoginChallengeByChallengeToken(token string) (domain.QRLoginChallenge, error)
	GetQRLoginChallengeByScanToken(token string) (domain.QRLoginChallenge, error)
	ClaimPendingQRLoginChallenge(challenge domain.QRLoginChallenge) error
	UpdateQRLoginChallenge(challenge domain.QRLoginChallenge) error
	DeleteQRLoginChallenge(challengeToken string) error
}

type AppStore interface {
	ListAppsByOwner(ownerID string) []domain.ClientApp
	ListAppsByOrg(orgID string) []domain.ClientApp
	ListApps() []domain.ClientApp
	ListAppsPaginated(page, pageSize int, statusFilter, nameKeyword, ownerType string) ([]domain.ClientApp, int, error)
	CountApps(status string) (int, error)
	CreateApp(app domain.ClientApp) (domain.ClientApp, error)
	UpdateApp(app domain.ClientApp) error
	BumpAppsAccessEpoch(appIDs []string, updatedAt time.Time) error
	FindAllowedGetLogoutClientsByURI(postLogoutURI string) ([]domain.ClientApp, error)
	DeleteApp(id string) error
	FindAppByClientID(clientID string) (domain.ClientApp, error)
	GetApp(id string) (domain.ClientApp, error)
}

type OAuthStore interface {
	SaveAuthorizationCode(code domain.AuthorizationCode) error
	ConsumeAuthorizationCode(value, clientID, redirectURI, expectedCodeChallenge string) (domain.AuthorizationCode, error)
	SaveConsent(consent domain.Consent) error
	ListConsentsByUser(userID string) []domain.Consent
	ListConsentsByUsers(userIDs []string) (map[string][]domain.Consent, error)
	ListConsentsByClientID(clientID string, includeRevoked bool) ([]domain.Consent, error)
	RevokeConsent(id string) error
	DeleteConsentsByUser(userID string) error
	SaveRefreshToken(token domain.RefreshToken) error
	GetRefreshToken(value string) (domain.RefreshToken, error)
	RotateRefreshToken(oldToken, expectedClientID string, next domain.RefreshToken) (domain.RefreshToken, error)
	RevokeRefreshToken(value string) error
	RevokeRefreshTokensByUser(userID string) error
	RevokeRefreshTokensByUserClient(userID, clientID string) error
	BatchRevokeRefreshTokensForClientsAndUsers(clientIDs, userIDs []string) error
	RevokeRefreshTokensByUserAndOrg(userID, orgID string) error
	RevokeRefreshTokensByOrg(orgID string) error
}

type DeveloperAccessStore interface {
	ListDeveloperGroups(ownerUserID string) ([]domain.DeveloperGroup, error)
	ListDeveloperGroupsByOrg(orgID string) ([]domain.DeveloperGroup, error)
	GetDeveloperGroup(id string) (domain.DeveloperGroup, error)
	CreateDeveloperGroup(group domain.DeveloperGroup) error
	UpdateDeveloperGroup(group domain.DeveloperGroup) error
	DeleteDeveloperGroup(id string) error
	ListDeveloperGroupMembers(groupID string) ([]string, error)
	AddDeveloperGroupMember(groupID, userID string) error
	RemoveDeveloperGroupMember(groupID, userID string) error
	CountDeveloperGroupMembersByOrg(orgID string) (map[string]domain.OrgGroupStats, error)
	CountDeveloperGroupMembersByOwner(ownerUserID string) (map[string]int, error)
	ListOrgGroupMembersPage(orgID, groupID string, filter domain.OrgGroupMemberFilter) ([]domain.OrgGroupMemberItem, int, domain.OrgGroupMemberSummary, error)
	BatchAddDeveloperGroupMembers(groupID string, userIDs []string, createdAt time.Time) (int, error)
	BatchRemoveDeveloperGroupMembers(groupID string, userIDs []string) (int, error)
	RemoveSuspendedOrgGroupMembers(orgID, groupID string) (int, error)
	RemoveSuspendedOrgGroupMembersWithIDs(orgID, groupID string) ([]string, error)
	ListExistingGroupMemberIDs(groupID string, userIDs []string) (map[string]bool, error)
	FilterOrgMemberUserIDs(orgID string, userIDs []string) ([]string, error)
	ListOrgMemberUserIDsByDepartment(orgID, departmentID string, includeSub bool) ([]string, error)
	FindOrgMembersByIdentifiers(orgID string, identifiers []string) ([]domain.OrgMember, error)
	ListUserGroupsByOwner(ownerUserID, userID string) ([]domain.DeveloperGroup, error)
	ListUserGroupsByOrg(orgID, userID string) ([]domain.DeveloperGroup, error)
	ListUserGroupIDsByOrgUsers(orgID string, userIDs []string) (map[string][]string, error)
	ListAppGroupBindings(appID string) ([]domain.AppGroupBinding, error)
	ReplaceAppGroupBindings(appID string, groupIDs []string, createdAt time.Time) error
	ListAppIDsByGroup(groupID string) ([]string, error)
	ListAppIDsByGroups(groupIDs []string) (map[string][]string, error)
	HasManagedUser(ownerUserID, userID string) (bool, error)
	ListManagedUsersPaginated(ownerUserID string, page, pageSize int, appID, emailKeyword string, groupIDs []string, now time.Time) ([]domain.DeveloperManagedUser, int, error)
	ListManagedUsersByOrgPaginated(orgID string, page, pageSize int, appID, emailKeyword string, groupIDs []string, now time.Time) ([]domain.DeveloperManagedUser, int, error)
	CreateOrUpdateAppUserBan(ban domain.AppUserBan) error
	GetActiveAppUserBan(appID, userID string, now time.Time) (domain.AppUserBan, error)
	ListAppUserBans(appID string, includeExpired bool, now time.Time) ([]domain.AppUserBan, error)
	DeleteAppUserBan(appID, userID string) error
	GetAppUserAccessVersion(appID, userID string) (domain.AppUserAccessVersion, error)
	BumpAppUserAccessVersion(appID, userID string, updatedAt time.Time) (domain.AppUserAccessVersion, error)
	BatchBumpAppUsersAccessVersion(appIDs, userIDs []string, updatedAt time.Time) error
	AppendDeveloperAccessLog(log domain.DeveloperAccessLog) error
	ListDeveloperAccessLogs(ownerUserID string, includeDeleted bool) ([]domain.DeveloperAccessLog, error)
	ListDeveloperAccessLogsPaginated(ownerUserID string, includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error)
	ListDeveloperAccessLogsByOrgPaginated(orgID string, includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error)
	ListAllDeveloperAccessLogs(includeDeleted bool) ([]domain.DeveloperAccessLog, error)
	ListAllDeveloperAccessLogsPaginated(includeDeleted bool, page, pageSize int) ([]domain.DeveloperAccessLog, int, error)
	SoftDeleteDeveloperAccessLogs(ownerUserID string, ids []string, deletedAt time.Time) error
	HardDeleteDeveloperAccessLogs(ids []string) error
}

type AuditSettingsStore interface {
	AppendAudit(log domain.AuditLog)
	ListAudit() []domain.AuditLog
	ListAuditPaginated(page, pageSize int) ([]domain.AuditLog, int, error)
	ListAuditByTarget(targetID string) []domain.AuditLog
	ListAuditByTargetPaginated(targetID string, page, pageSize int) ([]domain.AuditLog, int, error)
	ListDeveloperAuditLogsPaginated(actorID string, targetIDs []string, page, pageSize int) ([]domain.AuditLog, int, error)
	FilterDeletableDeveloperAuditLogIDs(actorID string, targetIDs, logIDs []string) ([]string, error)
	AggregateDeveloperOAuthMetrics(clientIDs []string) (map[string]domain.AppOAuthMetrics, error)
	DeleteAuditLogsByTarget(targetID string, startAt, endAt *time.Time) (int64, error)
	DeleteAuditLogs(ids []string) error
	AppendUserOperationLog(log domain.UserOperationLog)
	ListUserOperationLogs(userID string, page, pageSize int) ([]domain.UserOperationLog, int, error)
	DeleteUserOperationLogs(userID string, startAt, endAt *time.Time) (int64, error)
	AppendEmailSendLog(log domain.EmailSendLog)
	ListEmailSendLogs() []domain.EmailSendLog
	ListEmailSendLogsPaginated(page, pageSize int, keyword string) ([]domain.EmailSendLog, int, error)
	DeleteEmailSendLogs(ids []string) error
	AppendPhoneSendLog(log domain.PhoneSendLog)
	ListPhoneSendLogs() []domain.PhoneSendLog
	ListPhoneSendLogsPaginated(page, pageSize int, keyword string) ([]domain.PhoneSendLog, int, error)
	DeletePhoneSendLogs(ids []string) error
	DeleteAllAuditLogs() (int64, error)
	HardDeleteAllDeveloperAccessLogs() (int64, error)
	DeleteAllEmailSendLogs() (int64, error)
	DeleteAllPhoneSendLogs() (int64, error)
	ListAllUserOperationLogsPaginated(page, pageSize int, keyword, action string) ([]domain.AdminUserOperationLogItem, int, error)
	DeleteUserOperationLogsByIDs(ids []string) error
	DeleteAllUserOperationLogs() (int64, error)
	ListAllLoginHistoryPaginated(page, pageSize int, keyword, result string) ([]domain.AdminLoginHistoryItem, int, error)
	DeleteLoginHistoryByIDs(ids []string) error
	DeleteAllLoginHistory() (int64, error)
	ListAllUserNotificationsPaginated(page, pageSize int, keyword, notifType, status string) ([]domain.AdminUserNotificationItem, int, error)
	HardDeleteUserNotificationsByIDs(ids []string) error
	HardDeleteAllUserNotifications() (int64, error)
	CountAuditLogs() (int, error)
	ListPolicies() []domain.GatewayPolicy
	ListPoliciesByOrg(orgID string) []domain.GatewayPolicy
	GetPolicy(id string) (domain.GatewayPolicy, error)
	UpsertPolicy(policy domain.GatewayPolicy) error
	DeletePolicy(id string) error
	DeletePolicyByOrg(orgID, id string) error
	CountPolicies() (int, error)
	GetSettings(keys ...string) (map[string]string, error)
	UpsertSettings(values map[string]string) error
}

type RiskStore interface {
	InsertRiskEvent(event domain.RiskEvent) error
	ListRiskEvents(page, pageSize int, userID, eventType, level string) ([]domain.RiskEvent, int, error)
	ListRiskAccountSummaries(page, pageSize int, userID, level string, mediumThreshold, highThreshold, criticalThreshold, scoreWindowDays, failedLoginScoreWeight, failedLoginScoreCap int) ([]domain.RiskAccountSummary, int, error)
	DeleteRiskEvents(startAt, endAt *time.Time) (int64, error)
	CountRiskEventsSince(eventType, identifierHash, ip string, since time.Time) (int, error)
	UpsertDeviceProfile(profile domain.DeviceProfile) error
	GetDeviceProfile(userID, fingerprint string) (domain.DeviceProfile, error)
	CountUserDevicesSince(userID string, since time.Time) (int, error)
	TrustDevice(userID, fingerprint, reason, updatedBy string, trustedUntil, mitigatedUntil *time.Time) error
	ClearUserRiskProfile(userID string) error
	SetUserRiskFalsePositive(userID, note string, until time.Time) error
	GetUserRiskFalsePositiveUntil(userID string, now time.Time) (*time.Time, error)
	InsertLoginHistory(history domain.LoginHistory) error
	GetLastLoginHistory(userID string) (domain.LoginHistory, error)
	ListRecentSuccessfulLogins(userID string, since time.Time, limit int) ([]domain.LoginHistory, error)
	CountFailedLogins(identifierHash, ip string, since time.Time) (int, error)
	AddIPBlacklist(entry domain.IPBlacklistEntry) error
	RemoveIPBlacklist(ip string) error
	IsIPBlacklisted(ip string, now time.Time) (domain.IPBlacklistEntry, bool, error)
	ListIPBlacklist() ([]domain.IPBlacklistEntry, error)
	CountRiskEventsByLevel(since time.Time) (map[string]int, error)
}

type ScopeStore interface {
	ListScopes() []domain.ScopeDefinition
	GetScope(key string) (domain.ScopeDefinition, error)
	UpsertScope(scope domain.ScopeDefinition) error
	DeleteScope(key string) error
	CountAppsByScope(scope string) (int, error)
}

type CleanupStore interface {
	CleanupRuntimeData(plan CleanupPlan) error
}

type OrganizationStore interface {
	CreateOrganization(org domain.Organization) error
	GetOrganization(id string) (domain.Organization, error)
	FindOrganizationBySlug(slug string) (domain.Organization, error)
	ListOrganizations(page, pageSize int, keyword, statusFilter string) ([]domain.Organization, int, error)
	ListOrganizationsByUser(userID string) ([]domain.Organization, error)
	ListAllOrganizationsByUser(userID string) ([]domain.Organization, error)
	UpdateOrganization(org domain.Organization) error
	ListOrganizationsScheduledForDeletion(before time.Time) ([]domain.Organization, error)
	DeleteOrganization(id string) error
	UpsertOrgMember(member domain.OrgMember) error
	GetOrgMember(orgID, userID string) (domain.OrgMember, error)
	ListOrgMembers(orgID string, page, pageSize int, keyword, statusFilter, departmentID string) ([]domain.OrgMember, int, error)
	ListOrgMembersByAllowedDepartments(orgID string, allowedDepartmentIDs []string, includeSelfUserID string, page, pageSize int, keyword, statusFilter string) ([]domain.OrgMember, int, error)
	ListOrgMembersByUser(userID string) ([]domain.OrgMember, error)
	DeleteOrgMember(orgID, userID string) error
	CreateOrgInvitation(inv domain.OrgInvitation) error
	GetOrgInvitationByID(id string) (domain.OrgInvitation, error)
	GetOrgInvitationByToken(token string) (domain.OrgInvitation, error)
	ListOrgInvitationsByOrg(orgID string) ([]domain.OrgInvitation, error)
	ListOrgInvitationsByOrgPaged(orgID string, page, pageSize int) ([]domain.OrgInvitation, int, error)
	ListOrgInvitationsByOrgScopedPaged(orgID string, allowedDeptIDs []string, page, pageSize int) ([]domain.OrgInvitation, int, error)
	ListPendingOrgInvitationsByEmail(email string) ([]domain.OrgInvitation, error)
	UpdateOrgInvitationStatus(id string, status domain.OrgInvitationStatus, acceptedAt *time.Time) error
	RevokePendingOrgInvitationsByOrg(orgID string) error
	RevokePendingOrgInvitationsByEmail(orgID, email string) error
	AcceptOrgInvitationAtomic(invID, orgID, expectedEmail string, member domain.OrgMember, roleBinding *domain.RoleBinding, departmentID string, now time.Time) error
	DeleteOrgInvitation(orgID, id string) error
	BatchDeleteOrgInvitations(orgID string, ids []string) (int64, error)
	CreateOrgDepartment(dept domain.OrgDepartment) error
	GetOrgDepartment(id string) (domain.OrgDepartment, error)
	ListOrgDepartments(orgID string) ([]domain.OrgDepartment, error)
	UpdateOrgDepartment(dept domain.OrgDepartment) error
	UpdateOrgDepartmentPaths(orgID, oldPrefix, newPrefix string) error
	MoveOrgDepartmentAtomic(dept domain.OrgDepartment, oldPrefix, newPrefix string) error
	DeleteOrgDepartment(orgID, id string) error
	ReplaceOrgMemberDepartments(orgID, userID string, departmentIDs []string, primaryDeptID string, createdAt time.Time) error
	ListOrgMemberDepartments(orgID, userID string) ([]domain.OrgMemberDepartment, error)
	ListOrgMemberDepartmentsByUsers(orgID string, userIDs []string) (map[string][]string, error)
	ListOrgEmailDomains(orgID string) ([]domain.OrgEmailDomain, error)
	ListAllOrgEmailDomains() ([]domain.OrgEmailDomain, error)
	GetOrgEmailDomain(domainName string) (domain.OrgEmailDomain, error)
	GetOrgEmailDomainByOrg(orgID, domainName string) (domain.OrgEmailDomain, error)
	CreateOrgEmailDomain(item domain.OrgEmailDomain) error
	MarkOrgEmailDomainVerified(orgID, domainName string, verifiedAt time.Time) error
	DeleteOrgEmailDomain(orgID, domainName string) error
	ReplaceOrgVerifiedEmailDomains(orgID string, domains []string, now time.Time) error
	FindActiveOrgByVerifiedEmailDomain(domainName string) (domain.Organization, error)
}

type RBACStore interface {
	CreateRole(role domain.RBACRole) error
	GetRole(id string) (domain.RBACRole, error)
	GetRolesByIDs(ids []string) (map[string]domain.RBACRole, error)
	FindRoleByCode(scope domain.RoleScope, orgID, code string) (domain.RBACRole, error)
	ListRoles(scope domain.RoleScope, orgID string) ([]domain.RBACRole, error)
	UpdateRole(role domain.RBACRole) error
	DeleteRole(id string) error
	CreateRoleBinding(binding domain.RoleBinding) error
	DeleteRoleBinding(id string) error
	DeleteRoleBindingProtected(id string, guardLastActiveOwnerOrSuper bool) error
	DeleteRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string) error
	ReplaceRoleBindingsBySubject(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, bindings []domain.RoleBinding) error
	ReplaceRoleBindingsBySubjectProtected(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectID string, bindings []domain.RoleBinding, guardLastActiveOwnerOrSuper bool) error
	ListRoleBindings(scope domain.RoleScope, orgID string) ([]domain.RoleBinding, error)
	ListRoleBindingsBySubjects(scope domain.RoleScope, orgID string, subjectType domain.RoleSubjectType, subjectIDs []string) ([]domain.RoleBinding, error)
	ListRoleBindingsByOrgsAndUser(orgIDs []string, userID string) (map[string][]domain.RoleBinding, error)
	ListRoleBindingsByRole(roleID string) ([]domain.RoleBinding, error)
}

type Store interface {
	UserStore
	VerificationStore
	PasskeyStore
	PhoneBindingChallengeStore
	SecurityPolicyStore
	SessionStore
	QRLoginStore
	AppStore
	OAuthStore
	DeveloperAccessStore
	AuditSettingsStore
	RiskStore
	ScopeStore
	CleanupStore
	OrganizationStore
	RBACStore
}
