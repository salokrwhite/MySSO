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

func orgIndexExists(db *sql.DB, tableName, indexName string) (bool, error) {
	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.statistics
		WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?
	`, tableName, indexName).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func ensureOrgAndRBACTables(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS organizations (
			id VARCHAR(64) NOT NULL,
			slug VARCHAR(128) NOT NULL,
			name VARCHAR(255) NOT NULL,
			logo_url VARCHAR(512) NOT NULL DEFAULT '',
			description TEXT,
			org_type VARCHAR(32) NOT NULL DEFAULT 'enterprise',
			status VARCHAR(32) NOT NULL DEFAULT 'active',
			owner_user_id VARCHAR(64) NOT NULL DEFAULT '',
			settings_json JSON DEFAULT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_organizations_slug (slug),
			KEY idx_organizations_owner_user_id (owner_user_id),
			KEY idx_organizations_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS org_members (
			id VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'active',
			employee_no VARCHAR(128) NOT NULL DEFAULT '',
			title VARCHAR(128) NOT NULL DEFAULT '',
			joined_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_org_member (org_id, user_id),
			KEY idx_org_members_user_id (user_id),
			KEY idx_org_members_org_status (org_id, status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS org_invitations (
			id VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL,
			email VARCHAR(255) NOT NULL,
			inviter_user_id VARCHAR(64) NOT NULL DEFAULT '',
			role_id VARCHAR(64) NOT NULL DEFAULT '',
			department_id VARCHAR(64) NOT NULL DEFAULT '',
			token VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			expires_at DATETIME NOT NULL,
			accepted_at DATETIME DEFAULT NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_org_invitation_token (token),
			KEY idx_org_invitations_org_status (org_id, status),
			KEY idx_org_invitations_email_status (email, status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS org_departments (
			id VARCHAR(64) NOT NULL,
			org_id VARCHAR(64) NOT NULL,
			parent_id VARCHAR(64) NOT NULL DEFAULT '',
			path VARCHAR(1024) NOT NULL DEFAULT '',
			name VARCHAR(255) NOT NULL,
			sort_order INT NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			KEY idx_org_departments_org_parent (org_id, parent_id),
			KEY idx_org_departments_org_path (org_id, path(255))
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS org_member_departments (
			id BIGINT(20) NOT NULL AUTO_INCREMENT,
			org_id VARCHAR(64) NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			department_id VARCHAR(64) NOT NULL,
			is_primary TINYINT(1) NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_org_member_dept (org_id, user_id, department_id),
			KEY idx_org_member_dept_user (org_id, user_id),
			KEY idx_org_member_dept_dept (department_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS roles (
			id VARCHAR(64) NOT NULL,
			scope VARCHAR(32) NOT NULL,
			org_id VARCHAR(64) NOT NULL DEFAULT '',
			code VARCHAR(128) NOT NULL,
			name VARCHAR(128) NOT NULL,
			description VARCHAR(500) NOT NULL DEFAULT '',
			is_builtin TINYINT(1) NOT NULL DEFAULT 0,
			data_scope VARCHAR(32) NOT NULL DEFAULT 'all',
			permissions_json TEXT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_roles_scope_org_code (scope, org_id, code),
			KEY idx_roles_scope_org (scope, org_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS role_bindings (
			id VARCHAR(64) NOT NULL,
			scope VARCHAR(32) NOT NULL,
			org_id VARCHAR(64) NOT NULL DEFAULT '',
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(64) NOT NULL,
			role_id VARCHAR(64) NOT NULL,
			created_at DATETIME NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uniq_role_binding (scope, org_id, subject_type, subject_id, role_id),
			KEY idx_role_bindings_subject (scope, org_id, subject_type, subject_id),
			KEY idx_role_bindings_role_id (role_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func ensureOrgAndRBACColumns(db *sql.DB) error {
	type colDef struct {
		table string
		col   string
		ddl   string
	}
	cols := []colDef{
		{"users", "account_type", "ALTER TABLE users ADD COLUMN account_type VARCHAR(32) NOT NULL DEFAULT 'personal' AFTER role"},
		{"users", "home_org_id", "ALTER TABLE users ADD COLUMN home_org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER account_type"},
		{"users", "can_create_org", "ALTER TABLE users ADD COLUMN can_create_org TINYINT(1) NOT NULL DEFAULT 0 AFTER home_org_id"},
		{"users", "org_creation_application_json", "ALTER TABLE users ADD COLUMN org_creation_application_json TEXT NULL AFTER can_create_org"},
		{"users", "email_verified", "ALTER TABLE users ADD COLUMN email_verified TINYINT(1) NOT NULL DEFAULT 1 AFTER email"},
		{"users", "freeze_source", "ALTER TABLE users ADD COLUMN freeze_source VARCHAR(32) NOT NULL DEFAULT '' AFTER freeze_reason"},
		{"verification_codes", "failed_attempts", "ALTER TABLE verification_codes ADD COLUMN failed_attempts INT NOT NULL DEFAULT 0 AFTER code"},
		{"client_apps", "org_id", "ALTER TABLE client_apps ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER owner_user_id"},
		{"org_groups", "org_id", "ALTER TABLE org_groups ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER owner_user_id"},
		{"org_audit_logs", "org_id", "ALTER TABLE org_audit_logs ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER owner_user_id"},
		{"sessions", "active_org_id", "ALTER TABLE sessions ADD COLUMN active_org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER role"},
		{"authorization_codes", "org_id", "ALTER TABLE authorization_codes ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER user_id"},
		{"refresh_tokens", "org_id", "ALTER TABLE refresh_tokens ADD COLUMN org_id VARCHAR(64) NOT NULL DEFAULT '' AFTER user_id"},
	}
	for _, item := range cols {
		exists, err := columnExists(db, item.table, item.col)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.Exec(item.ddl); err != nil {
				return err
			}
		}
	}

	type idxDef struct {
		table string
		name  string
		ddl   string
	}
	idxs := []idxDef{
		{"users", "idx_users_home_org_id", "ALTER TABLE users ADD INDEX idx_users_home_org_id (home_org_id)"},
		{"client_apps", "idx_client_apps_org_id", "ALTER TABLE client_apps ADD INDEX idx_client_apps_org_id (org_id)"},
		{"org_groups", "idx_developer_groups_org_id", "ALTER TABLE org_groups ADD INDEX idx_developer_groups_org_id (org_id)"},
		{"org_audit_logs", "idx_developer_access_logs_org_created_at", "ALTER TABLE org_audit_logs ADD INDEX idx_developer_access_logs_org_created_at (org_id, created_at)"},
	}
	for _, idx := range idxs {
		exists, err := orgIndexExists(db, idx.table, idx.name)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.Exec(idx.ddl); err != nil {
				return err
			}
		}
	}

	// Backfill freeze_source for legacy frozen accounts once.
	if !hasMigrationMarker(db, "migration_users_freeze_source_v1") {
		_, _ = db.Exec(`
			UPDATE users
			SET freeze_source = CASE
				WHEN freeze_reason IN ('Suspended by organization administrator', 'Offboarded from organization', 'Organization deleted') THEN 'org'
				ELSE 'platform'
			END
			WHERE status = 'frozen' AND freeze_source = ''
		`)
		_ = setMigrationMarker(db, "migration_users_freeze_source_v1")
	}
	return nil
}

func ensureOrgEmailDomainsTable(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS org_email_domains (
			domain VARCHAR(191) NOT NULL,
			org_id VARCHAR(64) NOT NULL,
			verification_token VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			verified_domain VARCHAR(191) NULL,
			verified_at DATETIME NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			PRIMARY KEY (org_id, domain),
			UNIQUE KEY uniq_org_email_domains_verified (verified_domain),
			KEY idx_org_email_domains_domain (domain),
			KEY idx_org_email_domains_org_status (org_id, status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`); err != nil {
		return err
	}
	if err := ensureOrgEmailDomainsMultiOrgPendingSchema(db); err != nil {
		return err
	}

	var sysCount int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'system_settings'
	`).Scan(&sysCount); err != nil || sysCount == 0 {
		return err
	}

	var migrated string
	_ = db.QueryRow(`SELECT setting_value FROM system_settings WHERE setting_key = 'migration_org_email_domains_backfilled_v1' LIMIT 1`).Scan(&migrated)
	if strings.EqualFold(strings.TrimSpace(migrated), "true") {
		return nil
	}

	rows, err := db.Query(`SELECT id, settings_json FROM organizations WHERE settings_json IS NOT NULL`)
	if err != nil {
		return err
	}
	type orgDomainRow struct {
		orgID   string
		domains []string
	}
	var toBackfill []orgDomainRow
	for rows.Next() {
		var orgID string
		var raw sql.NullString
		if scanErr := rows.Scan(&orgID, &raw); scanErr != nil || !raw.Valid || strings.TrimSpace(raw.String) == "" {
			continue
		}
		var settings domain.OrgSettings
		if jsonErr := json.Unmarshal([]byte(raw.String), &settings); jsonErr != nil || len(settings.AllowedEmailDomains) == 0 {
			continue
		}
		toBackfill = append(toBackfill, orgDomainRow{orgID: orgID, domains: settings.AllowedEmailDomains})
	}
	rows.Close()

	now := time.Now().UTC()
	for _, item := range toBackfill {
		for _, rawDomain := range item.domains {
			d := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rawDomain), "@")))
			if d == "" {
				continue
			}
			tok := strings.ReplaceAll(uuid.NewString(), "-", "") + strings.ReplaceAll(uuid.NewString(), "-", "")
			_, _ = db.Exec(`
				INSERT IGNORE INTO org_email_domains (domain, org_id, verification_token, status, verified_domain, verified_at, created_at, updated_at)
				VALUES (?, ?, ?, 'verified', ?, ?, ?, ?)
			`, d, item.orgID, tok, d, now, now, now)
		}
	}

	_, _ = db.Exec(`
		INSERT INTO system_settings (setting_key, setting_value, updated_at)
		VALUES ('migration_org_email_domains_backfilled_v1', 'true', ?)
		ON DUPLICATE KEY UPDATE setting_value = 'true', updated_at = VALUES(updated_at)
	`, now)
	return nil
}

func ensureOrgGroupsTenantUniqueIndex(db *sql.DB) error {
	hasNew, err := orgIndexExists(db, "org_groups", "uniq_org_groups_org_name")
	if err != nil {
		return err
	}
	if !hasNew {
		// Deduplicate any pre-existing same-org duplicate group names before adding unique index.
		rows, qErr := db.Query(`
			SELECT id, org_id, name
			FROM org_groups
			ORDER BY created_at ASC, id ASC
		`)
		if qErr == nil {
			seen := map[string]struct{}{}
			type renameItem struct {
				id      string
				newName string
			}
			var renames []renameItem
			for rows.Next() {
				var id, orgID, name string
				if err := rows.Scan(&id, &orgID, &name); err != nil {
					continue
				}
				key := strings.ToLower(strings.TrimSpace(orgID)) + "::" + strings.ToLower(strings.TrimSpace(name))
				if _, dup := seen[key]; dup {
					suffix := id
					if len(suffix) > 6 {
						suffix = suffix[len(suffix)-6:]
					}
					renames = append(renames, renameItem{id: id, newName: fmt.Sprintf("%s (%s)", name, suffix)})
				} else {
					seen[key] = struct{}{}
				}
			}
			rows.Close()
			for _, r := range renames {
				_, _ = db.Exec(`UPDATE org_groups SET name = ? WHERE id = ?`, r.newName, r.id)
			}
		}
		if _, err := db.Exec(`ALTER TABLE org_groups ADD UNIQUE INDEX uniq_org_groups_org_name (org_id, name)`); err != nil {
			return err
		}
	}
	hasOld, err := orgIndexExists(db, "org_groups", "uniq_developer_group_owner_name")
	if err != nil {
		return err
	}
	if hasOld {
		_, _ = db.Exec(`ALTER TABLE org_groups DROP INDEX uniq_developer_group_owner_name`)
	}
	return nil
}
