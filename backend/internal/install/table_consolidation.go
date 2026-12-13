package install

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func consolidateAuxiliaryTables(db *sql.DB) error {
	if err := ensureColumn(db, "client_apps", "redirect_uris_json", `ALTER TABLE client_apps ADD COLUMN redirect_uris_json TEXT NULL AFTER allow_get_session_logout`); err != nil {
		return err
	}
	if err := ensureColumn(db, "client_apps", "post_logout_redirect_uris_json", `ALTER TABLE client_apps ADD COLUMN post_logout_redirect_uris_json TEXT NULL AFTER redirect_uris_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "client_apps", "scopes_json", `ALTER TABLE client_apps ADD COLUMN scopes_json TEXT NULL AFTER post_logout_redirect_uris_json`); err != nil {
		return err
	}
	if err := ensureColumn(db, "roles", "permissions_json", `ALTER TABLE roles ADD COLUMN permissions_json TEXT NULL AFTER data_scope`); err != nil {
		return err
	}
	if err := ensureColumn(db, "users", "security_policy_json", `ALTER TABLE users ADD COLUMN security_policy_json TEXT NULL AFTER mfa_secret`); err != nil {
		return err
	}

	if err := migrateClientRedirectURIsToApps(db); err != nil {
		return err
	}
	if err := migrateClientScopesToApps(db); err != nil {
		return err
	}
	if err := migrateRolePermissionsToRoles(db); err != nil {
		return err
	}
	if err := migrateUserSecurityPoliciesToUsers(db); err != nil {
		return err
	}
	if err := migratePasskeyUsageLogsToUserOperationLogs(db); err != nil {
		return err
	}
	return nil
}

func migrateClientRedirectURIsToApps(db *sql.DB) error {
	exists, err := tableExists(db, "client_redirect_uris")
	if err != nil || !exists {
		return err
	}
	hasURI, err := columnExists(db, "client_redirect_uris", "uri")
	if err != nil {
		return err
	}
	hasLegacyRedirectURI, err := columnExists(db, "client_redirect_uris", "redirect_uri")
	if err != nil {
		return err
	}

	loginMap := map[string][]string{}
	postLogoutMap := map[string][]string{}

	var query string
	if hasURI && hasLegacyRedirectURI {
		query = `SELECT app_id, COALESCE(uri_type, 'login'), COALESCE(NULLIF(uri, ''), COALESCE(redirect_uri, '')) FROM client_redirect_uris ORDER BY id ASC`
	} else if hasURI {
		query = `SELECT app_id, COALESCE(uri_type, 'login'), COALESCE(uri, '') FROM client_redirect_uris ORDER BY id ASC`
	} else {
		query = `SELECT app_id, 'login', COALESCE(redirect_uri, '') FROM client_redirect_uris ORDER BY id ASC`
	}

	rows, err := db.Query(query)
	if err != nil {
		return err
	}
	for rows.Next() {
		var appID, uriType, uri string
		if err := rows.Scan(&appID, &uriType, &uri); err != nil {
			rows.Close()
			return err
		}
		uri = strings.TrimSpace(uri)
		if appID == "" || uri == "" {
			continue
		}
		if strings.TrimSpace(uriType) == "post_logout" {
			postLogoutMap[appID] = append(postLogoutMap[appID], uri)
		} else {
			loginMap[appID] = append(loginMap[appID], uri)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	appIDs := map[string]struct{}{}
	for id := range loginMap {
		appIDs[id] = struct{}{}
	}
	for id := range postLogoutMap {
		appIDs[id] = struct{}{}
	}
	for appID := range appIDs {
		loginJSON, _ := json.Marshal(loginMap[appID])
		if loginMap[appID] == nil {
			loginJSON = []byte("[]")
		}
		postLogoutJSON, _ := json.Marshal(postLogoutMap[appID])
		if postLogoutMap[appID] == nil {
			postLogoutJSON = []byte("[]")
		}
		if _, err := db.Exec(`
			UPDATE client_apps
			SET redirect_uris_json = COALESCE(NULLIF(redirect_uris_json, ''), ?),
			    post_logout_redirect_uris_json = COALESCE(NULLIF(post_logout_redirect_uris_json, ''), ?)
			WHERE id = ?
		`, string(loginJSON), string(postLogoutJSON), appID); err != nil {
			return err
		}
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS client_redirect_uris`)
	return err
}

func migrateClientScopesToApps(db *sql.DB) error {
	exists, err := tableExists(db, "client_scopes")
	if err != nil || !exists {
		return err
	}
	rows, err := db.Query(`SELECT app_id, scope FROM client_scopes ORDER BY id ASC`)
	if err != nil {
		return err
	}
	scopeMap := map[string][]string{}
	for rows.Next() {
		var appID, scope string
		if err := rows.Scan(&appID, &scope); err != nil {
			rows.Close()
			return err
		}
		scope = strings.TrimSpace(scope)
		if appID == "" || scope == "" {
			continue
		}
		scopeMap[appID] = append(scopeMap[appID], scope)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for appID, scopes := range scopeMap {
		raw, _ := json.Marshal(scopes)
		if _, err := db.Exec(`
			UPDATE client_apps
			SET scopes_json = COALESCE(NULLIF(scopes_json, ''), ?)
			WHERE id = ?
		`, string(raw), appID); err != nil {
			return err
		}
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS client_scopes`)
	return err
}

func migrateRolePermissionsToRoles(db *sql.DB) error {
	exists, err := tableExists(db, "role_permissions")
	if err != nil || !exists {
		return err
	}
	rows, err := db.Query(`SELECT role_id, permission_code FROM role_permissions ORDER BY permission_code ASC`)
	if err != nil {
		return err
	}
	permMap := map[string][]string{}
	for rows.Next() {
		var roleID, code string
		if err := rows.Scan(&roleID, &code); err != nil {
			rows.Close()
			return err
		}
		code = strings.TrimSpace(code)
		if roleID == "" || code == "" {
			continue
		}
		permMap[roleID] = append(permMap[roleID], code)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for roleID, perms := range permMap {
		raw, _ := json.Marshal(perms)
		if _, err := db.Exec(`
			UPDATE roles
			SET permissions_json = COALESCE(NULLIF(permissions_json, ''), ?)
			WHERE id = ?
		`, string(raw), roleID); err != nil {
			return err
		}
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS role_permissions`)
	return err
}

func migrateUserSecurityPoliciesToUsers(db *sql.DB) error {
	exists, err := tableExists(db, "user_security_policies")
	if err != nil || !exists {
		return err
	}
	rows, err := db.Query(`
		SELECT user_id,
		       force_phone_binding_next_login,
		       force_mfa_enrollment_next_login,
		       login_step_up_mode,
		       phone_binding_risk_mode,
		       phone_binding_risk_required,
		       phone_binding_risk_login_count,
		       created_at,
		       updated_at
		FROM user_security_policies
	`)
	if err != nil {
		return err
	}
	var policies []domain.UserSecurityPolicy
	for rows.Next() {
		var p domain.UserSecurityPolicy
		var mode string
		if err := rows.Scan(
			&p.UserID,
			&p.ForcePhoneBindingNextLogin,
			&p.ForceMFAEnrollmentNextLogin,
			&mode,
			&p.PhoneBindingRiskMode,
			&p.PhoneBindingRiskRequired,
			&p.PhoneBindingRiskLoginCount,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			rows.Close()
			return err
		}
		p.LoginStepUpMode = domain.LoginStepUpMode(mode)
		if p.LoginStepUpMode == "" {
			p.LoginStepUpMode = domain.LoginStepUpModeNone
		}
		policies = append(policies, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, p := range policies {
		raw, _ := json.Marshal(p)
		if _, err := db.Exec(`
			UPDATE users
			SET security_policy_json = COALESCE(NULLIF(security_policy_json, ''), ?)
			WHERE id = ?
		`, string(raw), p.UserID); err != nil {
			return err
		}
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS user_security_policies`)
	return err
}

func migratePasskeyUsageLogsToUserOperationLogs(db *sql.DB) error {
	exists, err := tableExists(db, "passkey_usage_logs")
	if err != nil || !exists {
		return err
	}
	rows, err := db.Query(`
		SELECT id, user_id, passkey_id, credential_id, event_type, source_ip, user_agent, result, failure_reason, created_at
		FROM passkey_usage_logs
	`)
	if err != nil {
		return err
	}
	type legacyRow struct {
		id, userID, passkeyID, credentialID, eventType, sourceIP, userAgent, result, failureReason string
		createdAt                                                                                  time.Time
	}
	var items []legacyRow
	for rows.Next() {
		var r legacyRow
		if err := rows.Scan(&r.id, &r.userID, &r.passkeyID, &r.credentialID, &r.eventType, &r.sourceIP, &r.userAgent, &r.result, &r.failureReason, &r.createdAt); err != nil {
			rows.Close()
			return err
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, r := range items {
		detail, _ := json.Marshal(map[string]string{
			"passkey_id":     r.passkeyID,
			"credential_id":  r.credentialID,
			"event_type":     r.eventType,
			"source_ip":      r.sourceIP,
			"user_agent":     r.userAgent,
			"result":         r.result,
			"failure_reason": r.failureReason,
		})
		if _, err := db.Exec(`
			INSERT IGNORE INTO user_operation_logs (id, user_id, action, target_id, detail_json, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, r.id, r.userID, "passkey_usage."+strings.TrimSpace(r.eventType), r.passkeyID, string(detail), r.createdAt); err != nil {
			return err
		}
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS passkey_usage_logs`)
	return err
}
