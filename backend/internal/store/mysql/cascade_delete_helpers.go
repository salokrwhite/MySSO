package mysql

import (
	"database/sql"
)

func deleteAppsCascadeTx(tx *sql.Tx, appIDs, clientIDs []string) error {
	for _, chunk := range chunkStrings(appIDs, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		appQueries := []string{
			`DELETE FROM org_resource_delegations WHERE resource_type = 'app' AND resource_id IN (` + clause + `)`,
			`DELETE FROM app_role_bindings WHERE app_id IN (` + clause + `)`,
			`DELETE rr FROM app_role_resources rr INNER JOIN app_roles r ON r.id = rr.role_id WHERE r.app_id IN (` + clause + `)`,
			`DELETE FROM app_roles WHERE app_id IN (` + clause + `)`,
			`DELETE FROM app_resources WHERE app_id IN (` + clause + `)`,
			`DELETE FROM app_group_bindings WHERE app_id IN (` + clause + `)`,
			`DELETE FROM app_user_access_states WHERE app_id IN (` + clause + `)`,
			`DELETE FROM client_apps WHERE id IN (` + clause + `)`,
		}
		for _, q := range appQueries {
			// #nosec G202 -- clause consists solely of '?' placeholders.
			if _, err := tx.Exec(q, args...); err != nil {
				return err
			}
		}
	}
	for _, chunk := range chunkStrings(clientIDs, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		clientQueries := []string{
			`DELETE FROM authorization_codes WHERE client_id IN (` + clause + `)`,
			`DELETE FROM refresh_tokens WHERE client_id IN (` + clause + `)`,
			`DELETE FROM consents WHERE client_id IN (` + clause + `)`,
		}
		for _, q := range clientQueries {
			// #nosec G202 -- clause consists solely of '?' placeholders.
			if _, err := tx.Exec(q, args...); err != nil {
				return err
			}
		}
	}
	return nil
}
