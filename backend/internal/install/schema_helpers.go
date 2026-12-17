package install

import (
	"database/sql"
	"errors"
	"strings"

	gomysql "github.com/go-sql-driver/mysql"
)

const (
	mysqlErrTableExists     uint16 = 1050
	mysqlErrDuplicateColumn uint16 = 1060
	mysqlErrDuplicateKey    uint16 = 1061
	mysqlErrCantDropKey     uint16 = 1091
)

func isMySQLErrorCode(err error, codes ...uint16) bool {
	if err == nil {
		return false
	}
	var mysqlErr *gomysql.MySQLError
	if !errors.As(err, &mysqlErr) {
		return false
	}
	for _, code := range codes {
		if mysqlErr.Number == code {
			return true
		}
	}
	return false
}

func refreshTableMetadataSnapshot(db *sql.DB, tableName string) {
	tKey := strings.ToLower(strings.TrimSpace(tableName))
	if tKey == "" {
		return
	}
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	activeSchemaMetaMu.RUnlock()
	if snap == nil {
		return
	}

	cRows, err := db.Query(`
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = ?
	`, tableName)
	if err != nil {
		return
	}
	var cols []string
	for cRows.Next() {
		var col string
		if scanErr := cRows.Scan(&col); scanErr != nil {
			_ = cRows.Close()
			return
		}
		cols = append(cols, strings.ToLower(col))
	}
	if err := cRows.Err(); err != nil {
		_ = cRows.Close()
		return
	}
	_ = cRows.Close()

	iRows, err := db.Query(`
		SELECT DISTINCT index_name FROM information_schema.statistics
		WHERE table_schema = DATABASE() AND table_name = ?
	`, tableName)
	if err != nil {
		return
	}
	var idxs []string
	for iRows.Next() {
		var idx string
		if scanErr := iRows.Scan(&idx); scanErr != nil {
			_ = iRows.Close()
			return
		}
		idxs = append(idxs, strings.ToLower(idx))
	}
	if err := iRows.Err(); err != nil {
		_ = iRows.Close()
		return
	}
	_ = iRows.Close()

	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil {
		activeSchemaMeta.tables[tKey] = true
		for _, col := range cols {
			activeSchemaMeta.columns[tKey+"."+col] = true
		}
		for _, idx := range idxs {
			activeSchemaMeta.indexes[tKey+"."+idx] = true
		}
	}
	activeSchemaMetaMu.Unlock()
}

func tableExists(db *sql.DB, tableName string) (bool, error) {
	key := strings.ToLower(strings.TrimSpace(tableName))
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil {
		exists := snap.tables[key]
		activeSchemaMetaMu.RUnlock()
		return exists, nil
	}
	activeSchemaMetaMu.RUnlock()

	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = ?
	`, tableName).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func columnExists(db *sql.DB, tableName, columnName string) (bool, error) {
	tKey := strings.ToLower(strings.TrimSpace(tableName))
	key := tKey + "." + strings.ToLower(strings.TrimSpace(columnName))
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil && snap.tables[tKey] {
		exists := snap.columns[key]
		activeSchemaMetaMu.RUnlock()
		return exists, nil
	}
	activeSchemaMetaMu.RUnlock()

	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?
	`, tableName, columnName).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		activeSchemaMetaMu.Lock()
		if activeSchemaMeta != nil && activeSchemaMeta.tables[tKey] {
			activeSchemaMeta.columns[key] = true
		}
		activeSchemaMetaMu.Unlock()
	}
	return count > 0, nil
}

func indexExists(db *sql.DB, tableName, indexName string) (bool, error) {
	tKey := strings.ToLower(strings.TrimSpace(tableName))
	key := tKey + "." + strings.ToLower(strings.TrimSpace(indexName))
	activeSchemaMetaMu.RLock()
	snap := activeSchemaMeta
	if snap != nil && snap.tables[tKey] {
		exists := snap.indexes[key]
		activeSchemaMetaMu.RUnlock()
		return exists, nil
	}
	activeSchemaMetaMu.RUnlock()

	var count int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM information_schema.statistics
		WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?
	`, tableName, indexName).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		activeSchemaMetaMu.Lock()
		if activeSchemaMeta != nil && activeSchemaMeta.tables[tKey] {
			activeSchemaMeta.indexes[key] = true
		}
		activeSchemaMetaMu.Unlock()
	}
	return count > 0, nil
}

func ensureTable(db *sql.DB, tableName, createDDL string) (bool, error) {
	exists, err := tableExists(db, tableName)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	if _, err := db.Exec(createDDL); err != nil && !isMySQLErrorCode(err, mysqlErrTableExists) {
		return false, err
	}
	refreshTableMetadataSnapshot(db, tableName)
	return true, nil
}

func ensureColumn(db *sql.DB, tableName, columnName, alterQuery string) error {
	exists, err := columnExists(db, tableName, columnName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err = db.Exec(alterQuery); err != nil && !isMySQLErrorCode(err, mysqlErrDuplicateColumn) {
		return err
	}
	tKey := strings.ToLower(strings.TrimSpace(tableName))
	key := tKey + "." + strings.ToLower(strings.TrimSpace(columnName))
	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil && activeSchemaMeta.tables[tKey] {
		activeSchemaMeta.columns[key] = true
	}
	activeSchemaMetaMu.Unlock()
	return nil
}

func ensureIndex(db *sql.DB, tableName, indexName, createQuery string) error {
	exists, err := indexExists(db, tableName, indexName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.Exec(createQuery); err != nil && !isMySQLErrorCode(err, mysqlErrDuplicateKey) {
		return err
	}
	tKey := strings.ToLower(strings.TrimSpace(tableName))
	key := tKey + "." + strings.ToLower(strings.TrimSpace(indexName))
	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil && activeSchemaMeta.tables[tKey] {
		activeSchemaMeta.indexes[key] = true
	}
	activeSchemaMetaMu.Unlock()
	return nil
}

func isSafeSchemaIdentifier(ident string) bool {
	if ident == "" {
		return false
	}
	for i := 0; i < len(ident); i++ {
		ch := ident[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' {
			continue
		}
		return false
	}
	return true
}

func dropIndexIfExists(db *sql.DB, tableName, indexName string) error {
	trimmedTable := strings.TrimSpace(tableName)
	trimmedIndex := strings.TrimSpace(indexName)
	tKey := strings.ToLower(trimmedTable)
	idxKey := strings.ToLower(trimmedIndex)
	if !isSafeSchemaIdentifier(trimmedTable) || !isSafeSchemaIdentifier(trimmedIndex) {
		return errors.New("valid table and index identifiers are required")
	}
	hasTable, err := tableExists(db, trimmedTable)
	if err != nil || !hasTable {
		return err
	}
	exists, err := indexExists(db, trimmedTable, trimmedIndex)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	// #nosec G202 -- trimmedTable and trimmedIndex are validated internal alphanumeric schema identifiers.
	if _, err := db.Exec("ALTER TABLE `" + trimmedTable + "` DROP INDEX `" + trimmedIndex + "`"); err != nil && !isMySQLErrorCode(err, mysqlErrCantDropKey) {
		return err
	}
	activeSchemaMetaMu.Lock()
	if activeSchemaMeta != nil {
		delete(activeSchemaMeta.indexes, tKey+"."+idxKey)
	}
	activeSchemaMetaMu.Unlock()
	return nil
}

func deleteOrphanRowsByIDSelect(db *sql.DB, table, selectOrphanIDsSQL string) error {
	for {
		rows, err := db.Query(selectOrphanIDsSQL)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var id string
			if scanErr := rows.Scan(&id); scanErr != nil {
				_ = rows.Close()
				return scanErr
			}
			if strings.TrimSpace(id) != "" {
				ids = append(ids, id)
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()
		if len(ids) == 0 {
			return nil
		}
		placeholders := make([]string, len(ids))
		args := make([]any, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- table is a fixed internal identifier and placeholders are fixed '?' tokens.
		if _, err := db.Exec(`DELETE FROM `+table+` WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...); err != nil {
			return err
		}
		if len(ids) < 500 {
			return nil
		}
	}
}

func cleanupOrphanOrgResourcesAndDelegations(db *sql.DB) error {
	hasOrgs, err := tableExists(db, "organizations")
	if err != nil || !hasOrgs {
		return err
	}
	if hasAPIRes, tErr := tableExists(db, "api_resources"); tErr != nil {
		return tErr
	} else if hasAPIRes {
		if err := deleteOrphanRowsByIDSelect(db, "api_resources", `
			SELECT ar.id
			FROM api_resources ar
			LEFT JOIN organizations o ON o.id = ar.org_id
			WHERE ar.org_id <> '' AND o.id IS NULL
			LIMIT 500
		`); err != nil {
			return err
		}
	}

	hasDelegations, err := tableExists(db, "org_resource_delegations")
	if err != nil || !hasDelegations {
		return err
	}
	if err := ensureIndex(db, "org_resource_delegations", "idx_org_res_delegation_res_only", `ALTER TABLE org_resource_delegations ADD INDEX idx_org_res_delegation_res_only (resource_type, resource_id)`); err != nil {
		return err
	}
	if err := ensureIndex(db, "org_resource_delegations", "idx_org_res_delegation_user_only", `ALTER TABLE org_resource_delegations ADD INDEX idx_org_res_delegation_user_only (user_id)`); err != nil {
		return err
	}

	if err := deleteOrphanRowsByIDSelect(db, "org_resource_delegations", `
		SELECT d.id
		FROM org_resource_delegations d
		LEFT JOIN organizations o ON o.id = d.org_id
		WHERE o.id IS NULL
		LIMIT 500
	`); err != nil {
		return err
	}
	if hasUsers, uErr := tableExists(db, "users"); uErr != nil {
		return uErr
	} else if hasUsers {
		if err := deleteOrphanRowsByIDSelect(db, "org_resource_delegations", `
			SELECT d.id
			FROM org_resource_delegations d
			LEFT JOIN users u ON u.id = d.user_id
			WHERE u.id IS NULL
			LIMIT 500
		`); err != nil {
			return err
		}
	}
	if hasApps, aErr := tableExists(db, "client_apps"); aErr != nil {
		return aErr
	} else if hasApps {
		if err := deleteOrphanRowsByIDSelect(db, "org_resource_delegations", `
			SELECT d.id
			FROM org_resource_delegations d
			LEFT JOIN client_apps a ON a.id = d.resource_id AND a.org_id = d.org_id
			WHERE d.resource_type = 'app' AND a.id IS NULL
			LIMIT 500
		`); err != nil {
			return err
		}
	}
	if hasGroups, gErr := tableExists(db, "org_groups"); gErr != nil {
		return gErr
	} else if hasGroups {
		if err := deleteOrphanRowsByIDSelect(db, "org_resource_delegations", `
			SELECT d.id
			FROM org_resource_delegations d
			LEFT JOIN org_groups g ON g.id = d.resource_id AND g.org_id = d.org_id
			WHERE d.resource_type = 'group' AND g.id IS NULL
			LIMIT 500
		`); err != nil {
			return err
		}
	}
	return nil
}
