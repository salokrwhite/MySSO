package install

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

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

	// Converge legacy users.role RBAC state with explicit platform role bindings:
	// 1) Legacy admins without any platform binding are backfilled with the super-admin binding.
	// 2) Users holding an explicit super-admin binding are normalized to users.role='admin'.
	// 3) Stale legacy admins that only hold non-super platform bindings are normalized to users.role='user'.
	// All statements are idempotent and run on every startup.
	var superRoleID string
	if err := db.QueryRow(
		`SELECT id FROM roles WHERE scope = 'platform' AND org_id = '' AND code = ? LIMIT 1`,
		domain.RoleCodePlatformSuperAdmin,
	).Scan(&superRoleID); err == nil && superRoleID != "" {
		if _, err := db.Exec(`
			INSERT IGNORE INTO role_bindings (id, scope, org_id, subject_type, subject_id, role_id, created_at)
			SELECT CONCAT('rb_boot_', u.id), 'platform', '', 'user', u.id, ?, ?
			FROM users u
			WHERE u.role = 'admin'
			  AND NOT EXISTS (
				SELECT 1 FROM role_bindings rb
				WHERE rb.scope = 'platform' AND rb.org_id = '' AND rb.subject_type = 'user' AND rb.subject_id = u.id
			  )
		`, superRoleID, now); err != nil {
			return err
		}
		if _, err := db.Exec(`
			UPDATE users
			SET role = 'admin',
				auth_version = COALESCE(auth_version, 1) + 1,
				updated_at = ?
			WHERE role <> 'admin'
			  AND EXISTS (
				SELECT 1 FROM role_bindings rb
				INNER JOIN roles r ON r.id = rb.role_id
				WHERE rb.scope = 'platform' AND rb.org_id = ''
				  AND rb.subject_type = 'user' AND rb.subject_id = users.id
				  AND r.code = ?
			  )
		`, now, domain.RoleCodePlatformSuperAdmin); err != nil {
			return err
		}
		if _, err := db.Exec(`
			UPDATE users
			SET role = 'user',
				auth_version = COALESCE(auth_version, 1) + 1,
				updated_at = ?
			WHERE role = 'admin'
			  AND NOT EXISTS (
				SELECT 1 FROM role_bindings rb
				INNER JOIN roles r ON r.id = rb.role_id
				WHERE rb.scope = 'platform' AND rb.org_id = ''
				  AND rb.subject_type = 'user' AND rb.subject_id = users.id
				  AND r.code = ?
			  )
		`, now, domain.RoleCodePlatformSuperAdmin); err != nil {
			return err
		}
	}
	return nil
}

func ensureGatewayPolicyOrgIDColumn(db *sql.DB) error {
	if db == nil {
		return nil
	}
	if err := ensureColumn(db, "gateway_policies", "org_id", `ALTER TABLE gateway_policies ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER id`); err != nil {
		return fmt.Errorf("add gateway_policies.org_id: %w", err)
	}
	if err := ensureIndex(db, "gateway_policies", "idx_gateway_policies_org_enabled", `ALTER TABLE gateway_policies ADD INDEX idx_gateway_policies_org_enabled (org_id, enabled)`); err != nil {
		return fmt.Errorf("add idx_gateway_policies_org_enabled: %w", err)
	}
	return nil
}

func ensureOrganizationDeletionColumns(db *sql.DB) error {
	if err := ensureColumn(db, "organizations", "deletion_requested_at", `ALTER TABLE organizations ADD COLUMN deletion_requested_at DATETIME NULL AFTER settings_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "organizations", "deletion_scheduled_at", `ALTER TABLE organizations ADD COLUMN deletion_scheduled_at DATETIME NULL AFTER deletion_requested_at`); err != nil {
		return err
	}
	return ensureIndex(db, "organizations", "idx_organizations_deletion_scheduled_at", `ALTER TABLE organizations ADD INDEX idx_organizations_deletion_scheduled_at (deletion_scheduled_at)`)
}
