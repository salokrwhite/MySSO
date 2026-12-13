package install

import (
	"database/sql"
	"fmt"
)

func migrateLegacyVerificationCodes(db *sql.DB) error {
	if exists, err := tableExists(db, "email_verification_codes"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT IGNORE INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
			SELECT id, 'email', email, country, purpose, code, expires_at, consumed, created_at
			FROM email_verification_codes
		`); err != nil {
			return err
		}
	}
	if exists, err := tableExists(db, "sms_verification_codes"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT IGNORE INTO verification_codes (id, channel, target, country, purpose, code, expires_at, consumed, created_at)
			SELECT id, 'sms', phone, '', purpose, code, expires_at, consumed, created_at
			FROM sms_verification_codes
		`); err != nil {
			return err
		}
	}
	return nil
}

func migrateLegacyAuthChallenges(db *sql.DB) error {
	migrations := []struct {
		table string
		query string
	}{
		{
			table: "mfa_login_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'mfa_login', user_id, method, target, '', NULL, expires_at, NULL, created_at
				FROM mfa_login_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
		{
			table: "passkey_registration_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'passkey_registration', user_id, '', '', '', session_data_json, expires_at, NULL, created_at
				FROM passkey_registration_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
		{
			table: "passkey_login_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'passkey_login', '', '', '', '', session_data_json, expires_at, NULL, created_at
				FROM passkey_login_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
		{
			table: "phone_binding_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'phone_binding', user_id, '', reason, acr, NULL, expires_at, NULL, created_at
				FROM phone_binding_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
		{
			table: "login_step_up_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'login_step_up', user_id, login_method, '', acr,
					JSON_OBJECT('effective_mode', effective_mode, 'email_target', email_target, 'phone_target', phone_target),
					expires_at, NULL, created_at
				FROM login_step_up_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
		{
			table: "login_mfa_enrollment_challenges",
			query: `
				INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
				SELECT token, 'login_mfa_enrollment', user_id, login_method, '', acr, NULL, expires_at, NULL, created_at
				FROM login_mfa_enrollment_challenges
				WHERE expires_at >= UTC_TIMESTAMP()
			`,
		},
	}
	for _, migration := range migrations {
		exists, err := tableExists(db, migration.table)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := db.Exec(migration.query); err != nil {
			return err
		}
	}
	if err := migrateLegacyDeletionLoginChallenges(db); err != nil {
		return err
	}
	if err := migrateLegacyQRLoginChallenges(db); err != nil {
		return err
	}
	return nil
}

func migrateLegacyQRLoginChallenges(db *sql.DB) error {
	exists, err := tableExists(db, "qr_login_challenges")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	_, err = db.Exec(`
		INSERT IGNORE INTO auth_challenges (
			token, challenge_type, lookup_token, status, user_id, channel, target, acr,
			payload_json, expires_at, consumed_at, created_at, updated_at
		)
		SELECT challenge_token, 'qr_login', scan_token, status, user_id, 'qr', '', 'urn:mysso:acr:qr-login',
			JSON_OBJECT(
				'user_email', user_email,
				'user_display_name', user_display_name,
				'user_role', user_role,
				'session_token', session_token,
				'ip', ip,
				'user_agent', user_agent
			),
			expires_at, NULL, created_at, updated_at
		FROM qr_login_challenges
		WHERE expires_at >= UTC_TIMESTAMP()
	`)
	return err
}

func migrateLegacyDeletionLoginChallenges(db *sql.DB) error {
	exists, err := tableExists(db, "deletion_login_challenges")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	hasACR, err := columnExists(db, "deletion_login_challenges", "acr")
	if err != nil {
		return err
	}
	acrExpr := "''"
	if hasACR {
		acrExpr = "acr"
	}
	_, err = db.Exec(fmt.Sprintf(`
		INSERT IGNORE INTO auth_challenges (token, challenge_type, user_id, channel, target, acr, payload_json, expires_at, consumed_at, created_at)
		SELECT token, 'deletion_login', user_id, '', '', %s,
			JSON_OBJECT('deletion_scheduled_at', DATE_FORMAT(deletion_scheduled_at, '%%Y-%%m-%%dT%%H:%%i:%%sZ')),
			expires_at, NULL, created_at
		FROM deletion_login_challenges
		WHERE expires_at >= UTC_TIMESTAMP()
	`, acrExpr))
	return err
}

func migrateLegacyClientPostLogoutRedirectURIs(db *sql.DB) error {
	exists, err := tableExists(db, "client_post_logout_redirect_uris")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	_, err = db.Exec(`
		INSERT IGNORE INTO client_redirect_uris (app_id, uri_type, uri)
		SELECT app_id, 'post_logout', post_logout_redirect_uri
		FROM client_post_logout_redirect_uris
	`)
	return err
}

func migrateLegacySendLogs(db *sql.DB) error {
	if exists, err := tableExists(db, "email_send_logs"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT IGNORE INTO send_logs (id, channel, target, content, account_email, created_at)
			SELECT id, 'email', target_email, content, account_email, created_at
			FROM email_send_logs
		`); err != nil {
			return err
		}
	}
	if exists, err := tableExists(db, "phone_send_logs"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT IGNORE INTO send_logs (id, channel, target, content, account_email, created_at)
			SELECT id, 'sms', target_phone, content, account_email, created_at
			FROM phone_send_logs
		`); err != nil {
			return err
		}
	}
	return nil
}

func migrateLegacyAppUserAccessStates(db *sql.DB) error {
	if exists, err := tableExists(db, "app_user_access_versions"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT INTO app_user_access_states (app_id, user_id, access_version, updated_at)
			SELECT app_id, user_id, version, updated_at
			FROM app_user_access_versions
			ON DUPLICATE KEY UPDATE
				app_user_access_states.access_version = GREATEST(app_user_access_states.access_version, VALUES(access_version)),
				app_user_access_states.updated_at = GREATEST(app_user_access_states.updated_at, VALUES(updated_at))
		`); err != nil {
			return err
		}
	}
	if exists, err := tableExists(db, "app_user_bans"); err != nil {
		return err
	} else if exists {
		if _, err := db.Exec(`
			INSERT INTO app_user_access_states (app_id, user_id, access_version, ban_id, ban_reason, ban_expires_at, ban_created_at, ban_updated_at, updated_at)
			SELECT app_id, user_id, 1, id, reason, expires_at, created_at, updated_at, updated_at
			FROM app_user_bans
			ON DUPLICATE KEY UPDATE
				ban_id = VALUES(ban_id),
				ban_reason = VALUES(ban_reason),
				ban_expires_at = VALUES(ban_expires_at),
				ban_created_at = VALUES(ban_created_at),
				ban_updated_at = VALUES(ban_updated_at),
				app_user_access_states.updated_at = GREATEST(app_user_access_states.updated_at, VALUES(updated_at))
		`); err != nil {
			return err
		}
	}
	return nil
}
