package install

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func seedBuiltinPlatformRoles(db *sql.DB) error {
	now := time.Now().UTC()
	type roleSeed struct {
		id          string
		code        string
		name        string
		description string
		perms       []string
	}
	seeds := []roleSeed{
		{
			id:          "role_platform_super_admin",
			code:        domain.RoleCodePlatformSuperAdmin,
			name:        "Super Administrator",
			description: "Full access to all platform governance, security, RBAC, and organization features.",
			perms:       []string{domain.PermPlatformWildcard},
		},
		{
			id:          "role_platform_security_admin",
			code:        domain.RoleCodePlatformSecurityAdmin,
			name:        "Security & Audit Administrator",
			description: "Manage risk control, IP blacklist, audit logs, and send logs.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformRiskRead,
				domain.PermPlatformRiskWrite,
				domain.PermPlatformAuditRead,
				domain.PermPlatformSendLogsRead,
			},
		},
		{
			id:          "role_platform_app_reviewer",
			code:        domain.RoleCodePlatformAppReviewer,
			name:        "Application Reviewer",
			description: "Review, approve, reject, or disable OIDC client applications.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformAppsRead,
				domain.PermPlatformAppsReview,
			},
		},
		{
			id:          "role_platform_user_operator",
			code:        domain.RoleCodePlatformUserOperator,
			name:        "User Operations Administrator",
			description: "Inspect users, freeze/unfreeze accounts, and manage user security policies.",
			perms: []string{
				domain.PermPlatformDashboardRead,
				domain.PermPlatformUsersRead,
				domain.PermPlatformUsersWrite,
			},
		},
	}

	for _, seed := range seeds {
		permsJSON, _ := json.Marshal(seed.perms)
		var existingID string
		err := db.QueryRow(
			`SELECT id FROM roles WHERE scope = 'platform' AND org_id = '' AND code = ? LIMIT 1`,
			seed.code,
		).Scan(&existingID)
		if err == sql.ErrNoRows {
			existingID = seed.id
			if _, err := db.Exec(`
				INSERT INTO roles (id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at)
				VALUES (?, 'platform', '', ?, ?, ?, 1, 'all', ?, ?, ?)
			`, existingID, seed.code, seed.name, seed.description, string(permsJSON), now, now); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}

	// Seed enterprise OIDC scopes into scope_definitions if not present.
	orgScopes := []struct {
		key  string
		name string
		desc string
	}{
		{"org", "Organization Info", "Access active organization ID, slug, and name"},
		{"groups", "Organization Groups", "Access user's custom group memberships in the active organization"},
		{"roles", "Organization Roles", "Access user's assigned roles in the active organization"},
	}
	for _, sc := range orgScopes {
		if _, err := db.Exec(`
			INSERT IGNORE INTO scope_definitions (scope_key, display_name, description, enabled, developer_selectable, is_system, updated_at)
			VALUES (?, ?, ?, 1, 1, 1, ?)
		`, sc.key, sc.name, sc.desc, now); err != nil {
			return err
		}
	}
	return nil
}

func ensureBuiltinRolesForOrg(db *sql.DB, orgID string, now time.Time) (string, error) {
	type roleSeed struct {
		code        string
		name        string
		description string
		dataScope   string
		perms       []string
	}
	seeds := []roleSeed{
		{
			code:        domain.RoleCodeOrgOwner,
			name:        "Organization Owner",
			description: "Full administrative control over the organization, members, roles, apps, and settings.",
			dataScope:   string(domain.RoleDataScopeAll),
			perms:       []string{domain.PermOrgWildcard},
		},
		{
			code:        domain.RoleCodeOrgAdmin,
			name:        "Organization Admin",
			description: "Manage members, departments, custom groups, roles, apps, and settings.",
			dataScope:   string(domain.RoleDataScopeAll),
			perms: []string{
				domain.PermOrgOverviewRead,
				domain.PermOrgMembersRead,
				domain.PermOrgMembersWrite,
				domain.PermOrgDepartmentsRead,
				domain.PermOrgDepartmentsWrite,
				domain.PermOrgGroupsRead,
				domain.PermOrgGroupsWrite,
				domain.PermOrgAppsRead,
				domain.PermOrgAppsWrite,
				domain.PermOrgAccessRead,
				domain.PermOrgAccessWrite,
				domain.PermOrgRolesRead,
				domain.PermOrgRolesWrite,
				domain.PermOrgAuditRead,
				domain.PermOrgGatewayRead,
				domain.PermOrgGatewayWrite,
				domain.PermOrgSettingsRead,
				domain.PermOrgSettingsWrite,
			},
		},
		{
			code:        domain.RoleCodeOrgDeveloper,
			name:        "Application Developer",
			description: "Manage OIDC applications, access control groups, and view analytics/audit logs.",
			dataScope:   string(domain.RoleDataScopeAll),
			perms: []string{
				domain.PermOrgOverviewRead,
				domain.PermOrgAppsRead,
				domain.PermOrgAppsWrite,
				domain.PermOrgGroupsRead,
				domain.PermOrgGroupsWrite,
				domain.PermOrgAccessRead,
				domain.PermOrgAccessWrite,
				domain.PermOrgAuditRead,
				domain.PermOrgGatewayRead,
				domain.PermOrgGatewayWrite,
			},
		},
		{
			code:        domain.RoleCodeOrgMember,
			name:        "Organization Member",
			description: "Standard organization member with overview access.",
			dataScope:   string(domain.RoleDataScopeSelf),
			perms: []string{
				domain.PermOrgOverviewRead,
			},
		},
	}

	var ownerRoleID string
	for _, seed := range seeds {
		permsJSON, _ := json.Marshal(seed.perms)
		var roleID string
		err := db.QueryRow(
			`SELECT id FROM roles WHERE scope = 'org' AND org_id = ? AND code = ? LIMIT 1`,
			orgID, seed.code,
		).Scan(&roleID)
		if err == sql.ErrNoRows {
			roleID = "role_" + uuid.NewString()
			if _, err := db.Exec(`
				INSERT INTO roles (id, scope, org_id, code, name, description, is_builtin, data_scope, permissions_json, created_at, updated_at)
				VALUES (?, 'org', ?, ?, ?, ?, 1, ?, ?, ?, ?)
			`, roleID, orgID, seed.code, seed.name, seed.description, seed.dataScope, string(permsJSON), now, now); err != nil {
				return "", err
			}
		} else if err != nil {
			return "", err
		}
		if seed.code == domain.RoleCodeOrgOwner {
			ownerRoleID = roleID
		}
	}
	return ownerRoleID, nil
}

func migrateLegacyAdminsAndDevelopers(db *sql.DB) error {
	now := time.Now().UTC()

	// 1. Ensure all legacy role='admin' users have platform_super_admin binding.
	var superAdminRoleID string
	if err := db.QueryRow(
		`SELECT id FROM roles WHERE scope = 'platform' AND org_id = '' AND code = ? LIMIT 1`,
		domain.RoleCodePlatformSuperAdmin,
	).Scan(&superAdminRoleID); err != nil {
		return err
	}

	adminRows, err := db.Query(`SELECT id FROM users WHERE role = 'admin'`)
	if err != nil {
		return err
	}
	var adminUserIDs []string
	for adminRows.Next() {
		var uid string
		if err := adminRows.Scan(&uid); err != nil {
			adminRows.Close()
			return err
		}
		adminUserIDs = append(adminUserIDs, uid)
	}
	adminRows.Close()

	for _, uid := range adminUserIDs {
		var bindCount int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM role_bindings WHERE scope = 'platform' AND org_id = '' AND subject_type = 'user' AND subject_id = ?`,
			uid,
		).Scan(&bindCount); err != nil {
			return err
		}
		if bindCount == 0 {
			if _, err := db.Exec(`
				INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
				VALUES (?, 'platform', '', 'user', ?, ?, ?)
			`, "rb_"+uuid.NewString(), uid, superAdminRoleID, now); err != nil {
				return err
			}
		}
	}

	// 2. Migrate any legacy personal_workspace organizations to enterprise,
	// and migrate legacy developers (or users owning apps/groups without org_id) into enterprise orgs.
	if _, err := db.Exec(`UPDATE organizations SET org_type = 'enterprise' WHERE org_type = 'personal_workspace' OR org_type = ''`); err != nil {
		return fmt.Errorf("migrate personal_workspace organizations to enterprise: %w", err)
	}
	devRows, err := db.Query(`
		SELECT DISTINCT u.id, u.display_name, u.email
		FROM users u
		WHERE u.role = 'developer'
		   OR EXISTS (SELECT 1 FROM client_apps a WHERE a.owner_user_id = u.id AND a.org_id = '')
		   OR EXISTS (SELECT 1 FROM org_groups g WHERE g.owner_user_id = u.id AND g.org_id = '')
	`)
	if err != nil {
		return err
	}
	type devUser struct {
		id          string
		displayName string
		email       string
	}
	var devUsers []devUser
	for devRows.Next() {
		var d devUser
		if err := devRows.Scan(&d.id, &d.displayName, &d.email); err != nil {
			devRows.Close()
			return err
		}
		devUsers = append(devUsers, d)
	}
	devRows.Close()

	defaultSettingsJSON, _ := json.Marshal(domain.DefaultOrgSettings())
	for _, dev := range devUsers {
		var orgID string
		err := db.QueryRow(
			`SELECT id FROM organizations WHERE owner_user_id = ? LIMIT 1`,
			dev.id,
		).Scan(&orgID)
		if err == sql.ErrNoRows {
			orgID = "org_" + uuid.NewString()
			wsName := strings.TrimSpace(dev.displayName)
			if wsName == "" {
				wsName = strings.TrimSpace(strings.Split(dev.email, "@")[0])
			}
			if wsName == "" {
				wsName = "Workspace"
			}
			wsName = fmt.Sprintf("%s Workspace", wsName)
			slugSuffix := strings.ReplaceAll(dev.id, "_", "-")
			if len(slugSuffix) > 24 {
				slugSuffix = slugSuffix[len(slugSuffix)-24:]
			}
			slug := strings.ToLower("ws-" + slugSuffix)
			if _, err := db.Exec(`
				INSERT INTO organizations (id, slug, name, logo_url, description, org_type, status, owner_user_id, settings_json, created_at, updated_at)
				VALUES (?, ?, ?, '', '', 'enterprise', 'active', ?, ?, ?, ?)
			`, orgID, slug, wsName, dev.id, string(defaultSettingsJSON), now, now); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		ownerRoleID, err := ensureBuiltinRolesForOrg(db, orgID, now)
		if err != nil {
			return err
		}
		if _, err := db.Exec(`
			INSERT IGNORE INTO org_members (id, org_id, user_id, status, employee_no, title, joined_at, updated_at)
			VALUES (?, ?, ?, 'active', '', 'Owner', ?, ?)
		`, "om_"+uuid.NewString(), orgID, dev.id, now, now); err != nil {
			return err
		}
		if ownerRoleID != "" {
			if _, err := db.Exec(`
				INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
				VALUES (?, 'org', ?, 'user', ?, ?, ?)
			`, "rb_"+uuid.NewString(), orgID, dev.id, ownerRoleID, now); err != nil {
				return err
			}
		}

		if _, err := db.Exec(`UPDATE client_apps SET org_id = ? WHERE owner_user_id = ? AND org_id = ''`, orgID, dev.id); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE org_groups SET org_id = ? WHERE owner_user_id = ? AND org_id = ''`, orgID, dev.id); err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE org_audit_logs SET org_id = ? WHERE owner_user_id = ? AND org_id = ''`, orgID, dev.id); err != nil {
			return err
		}
	}

	return nil
}

func ensureGatewayPolicyOrgIDColumn(db *sql.DB) error {
	if db == nil {
		return nil
	}
	var colCount int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'gateway_policies' AND COLUMN_NAME = 'org_id'
	`).Scan(&colCount); err != nil {
		return fmt.Errorf("check gateway_policies.org_id: %w", err)
	}
	if colCount == 0 {
		if _, err := db.Exec(`ALTER TABLE gateway_policies ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER id`); err != nil {
			return fmt.Errorf("add gateway_policies.org_id: %w", err)
		}
	}

	var idxCount int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'gateway_policies' AND INDEX_NAME = 'idx_gateway_policies_org_enabled'
	`).Scan(&idxCount); err != nil {
		return fmt.Errorf("check idx_gateway_policies_org_enabled: %w", err)
	}
	if idxCount == 0 {
		if _, err := db.Exec(`ALTER TABLE gateway_policies ADD INDEX idx_gateway_policies_org_enabled (org_id, enabled)`); err != nil {
			return fmt.Errorf("add idx_gateway_policies_org_enabled: %w", err)
		}
	}

	// One-time migration backfill of org.gateway:read/write for legacy builtin roles.
	var migrated string
	_ = db.QueryRow(`SELECT setting_value FROM system_settings WHERE setting_key = 'migration_org_gateway_perms_backfilled_v1' LIMIT 1`).Scan(&migrated)
	if strings.EqualFold(strings.TrimSpace(migrated), "true") {
		return nil
	}

	rows, err := db.Query(`
		SELECT id, permissions_json
		FROM roles
		WHERE scope = 'org' AND is_builtin = 1 AND code IN ('org_admin', 'org_developer')
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	type rolePermRow struct {
		id    string
		perms []string
	}
	updates := []rolePermRow{}
	for rows.Next() {
		var id, raw string
		if scanErr := rows.Scan(&id, &raw); scanErr != nil {
			continue
		}
		var perms []string
		_ = json.Unmarshal([]byte(raw), &perms)
		hasRead := false
		hasWrite := false
		for _, p := range perms {
			if p == domain.PermOrgGatewayRead || p == domain.PermOrgWildcard {
				hasRead = true
			}
			if p == domain.PermOrgGatewayWrite || p == domain.PermOrgWildcard {
				hasWrite = true
			}
		}
		if !hasRead || !hasWrite {
			if !hasRead {
				perms = append(perms, domain.PermOrgGatewayRead)
			}
			if !hasWrite {
				perms = append(perms, domain.PermOrgGatewayWrite)
			}
			updates = append(updates, rolePermRow{id: id, perms: perms})
		}
	}
	for _, u := range updates {
		raw, _ := json.Marshal(u.perms)
		_, _ = db.Exec(`UPDATE roles SET permissions_json = ?, updated_at = ? WHERE id = ?`, string(raw), time.Now().UTC(), u.id)
	}
	_, _ = db.Exec(`
		INSERT INTO system_settings (setting_key, setting_value, updated_at)
		VALUES ('migration_org_gateway_perms_backfilled_v1', 'true', ?)
		ON DUPLICATE KEY UPDATE setting_value = 'true', updated_at = VALUES(updated_at)
	`, time.Now().UTC())
	return nil
}

// ensureOrganizationDeletionColumns adds deletion cooling-off columns and index to organizations.
func ensureOrganizationDeletionColumns(db *sql.DB) error {
	cols := []struct {
		name  string
		query string
	}{
		{
			name:  "deletion_requested_at",
			query: `ALTER TABLE organizations ADD COLUMN deletion_requested_at DATETIME NULL AFTER settings_json`,
		},
		{
			name:  "deletion_scheduled_at",
			query: `ALTER TABLE organizations ADD COLUMN deletion_scheduled_at DATETIME NULL AFTER deletion_requested_at`,
		},
	}
	for _, col := range cols {
		var count int
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = DATABASE() AND table_name = 'organizations' AND column_name = ?
		`, col.name).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := db.Exec(col.query); err != nil {
				return err
			}
		}
	}
	var idxCount int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.statistics
		WHERE table_schema = DATABASE() AND table_name = 'organizations' AND index_name = 'idx_organizations_deletion_scheduled_at'
	`).Scan(&idxCount); err != nil {
		return err
	}
	if idxCount == 0 {
		if _, err := db.Exec(`ALTER TABLE organizations ADD INDEX idx_organizations_deletion_scheduled_at (deletion_scheduled_at)`); err != nil {
			return err
		}
	}
	return nil
}

// renameDeveloperTablesToOrg idempotently renames legacy developer_* tables to org_* tables.
func renameDeveloperTablesToOrg(db *sql.DB) error {
	renames := []struct {
		oldName string
		newName string
		query   string
	}{
		{"developer_groups", "org_groups", `RENAME TABLE developer_groups TO org_groups`},
		{"developer_group_members", "org_group_members", `RENAME TABLE developer_group_members TO org_group_members`},
		{"developer_access_logs", "org_audit_logs", `RENAME TABLE developer_access_logs TO org_audit_logs`},
	}
	for _, r := range renames {
		var oldCount, newCount int
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.tables
			WHERE table_schema = DATABASE() AND table_name = ?
		`, r.oldName).Scan(&oldCount); err != nil {
			return err
		}
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.tables
			WHERE table_schema = DATABASE() AND table_name = ?
		`, r.newName).Scan(&newCount); err != nil {
			return err
		}
		if oldCount > 0 && newCount == 0 {
			if _, err := db.Exec(r.query); err != nil {
				return err
			}
		}
	}
	return nil
}

// normalizeLegacyDeveloperRoles migrates legacy users.role = 'developer' to 'user'
// after migrateLegacyAdminsAndDevelopers has ensured their org_owner workspaces exist.
func normalizeLegacyDeveloperRoles(db *sql.DB) error {
	_, err := db.Exec(`UPDATE users SET role = 'user' WHERE role = 'developer'`)
	return err
}
