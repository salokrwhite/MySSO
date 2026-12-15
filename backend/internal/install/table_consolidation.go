package install

import "database/sql"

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
	return nil
}
