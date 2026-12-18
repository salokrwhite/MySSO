package mysql

import (
	"database/sql"
	"strings"
	"time"
)

func inPlaceholders(values []string) (string, []any) {
	if len(values) == 0 {
		return "", nil
	}
	placeholders := make([]string, len(values))
	args := make([]any, len(values))
	for i, v := range values {
		placeholders[i] = "?"
		args[i] = v
	}
	return strings.Join(placeholders, ","), args
}

// execChunkedDelete executes a DELETE ... LIMIT <batchSize> statement repeatedly.
// When maxBatches > 0 (e.g. background scheduled cleanup), it caps execution at maxBatches
// per tick to prevent table-lock spikes; when maxBatches <= 0 (e.g. admin manual purge),
// it loops until affected < batchSize.
func (s *MySQLStore) execChunkedDelete(query string, args []any, batchSize, maxBatches int, pause time.Duration) (int64, error) {
	if batchSize <= 0 {
		batchSize = adminLogHardDeleteChunkSize
	}
	var totalDeleted int64
	for batch := 0; maxBatches <= 0 || batch < maxBatches; batch++ {
		res, err := s.db.Exec(query, args...)
		if err != nil {
			return totalDeleted, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return totalDeleted, err
		}
		totalDeleted += affected
		if affected < int64(batchSize) {
			break
		}
		if pause > 0 && (maxBatches <= 0 || batch+1 < maxBatches) {
			time.Sleep(pause)
		}
	}
	return totalDeleted, nil
}

func (s *MySQLStore) deleteRowsByIDs(table, idColumn string, ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		clause, args := inPlaceholders(chunk)
		// #nosec G202 -- table and idColumn are fixed internal identifiers; clause consists only of '?' tokens.
		if _, err := s.db.Exec(`DELETE FROM `+table+` WHERE `+idColumn+` IN (`+clause+`)`, args...); err != nil {
			return err
		}
	}
	return nil
}

func normalizePage(page, pageSize, defaultSize, maxSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || (maxSize > 0 && pageSize > maxSize) {
		pageSize = defaultSize
	}
	return page, pageSize
}

func (s *MySQLStore) queryBoundedUserJoinedLogPage(
	table, alias, userColumn, selectCols, whereSQL string,
	whereArgs []any,
	page, pageSize int,
) (*sql.Rows, int, error) {
	var total int
	// #nosec G202 -- table, alias, and whereSQL are fixed internal parameterized SQL fragments.
	countQuery := `SELECT COUNT(*) FROM (SELECT 1 FROM ` + table + ` ` + alias + whereSQL + ` LIMIT ?) bounded`
	countArgs := append(append([]any{}, whereArgs...), adminLogsBoundedCountLimit)
	if err := s.db.QueryRow(countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return nil, 0, nil
	}

	offset := (page - 1) * pageSize
	// #nosec G202 -- table, alias, selectCols, and whereSQL are fixed internal parameterized SQL fragments.
	listQuery := `
		SELECT ` + selectCols + `
		FROM (SELECT id FROM ` + table + ` ` + alias + whereSQL + ` ORDER BY ` + alias + `.created_at DESC, ` + alias + `.id DESC LIMIT ? OFFSET ?) page_ids
		INNER JOIN ` + table + ` ` + alias + ` ON ` + alias + `.id = page_ids.id
		LEFT JOIN users u ON u.id = ` + alias + `.` + userColumn + `
		ORDER BY ` + alias + `.created_at DESC, ` + alias + `.id DESC`
	listArgs := append(append([]any{}, whereArgs...), pageSize, offset)
	rows, err := s.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
