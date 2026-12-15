package mysql

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func scanPasskey(scanner interface{ Scan(dest ...any) error }) (domain.Passkey, error) {
	var item domain.Passkey
	var lastUsedAt sql.NullTime
	var transportsJSON string
	if err := scanner.Scan(
		&item.ID,
		&item.UserID,
		&item.Name,
		&item.CredentialID,
		&item.CredentialJSON,
		&item.SignCount,
		&item.AAGUID,
		&transportsJSON,
		&lastUsedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return domain.Passkey{}, ErrNotFound
		}
		return domain.Passkey{}, err
	}
	if lastUsedAt.Valid {
		t := lastUsedAt.Time
		item.LastUsedAt = &t
	}
	if transportsJSON != "" {
		_ = json.Unmarshal([]byte(transportsJSON), &item.Transports)
	}
	return item, nil
}

func (s *MySQLStore) ListPasskeysByUser(userID string) ([]domain.Passkey, error) {
	rows, err := s.db.Query(`
		SELECT id, user_id, name, credential_id, credential_json, sign_count, aaguid, transports_json, last_used_at, created_at, updated_at
		FROM passkeys
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Passkey, 0)
	for rows.Next() {
		item, scanErr := scanPasskey(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *MySQLStore) CountPasskeysByUsers(userIDs []string) (map[string]int, error) {
	out := make(map[string]int)
	if len(userIDs) == 0 {
		return out, nil
	}
	for _, chunk := range chunkStrings(userIDs, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`SELECT user_id, COUNT(*) FROM passkeys WHERE user_id IN (`+strings.Join(placeholders, ",")+`) GROUP BY user_id`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var uid string
			var cnt int
			if scanErr := rows.Scan(&uid, &cnt); scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			out[uid] = cnt
		}
		_ = rows.Close()
	}
	return out, nil
}

func (s *MySQLStore) ListAllPasskeys() []domain.Passkey {
	rows, err := s.db.Query(`
		SELECT id, user_id, name, credential_id, credential_json, sign_count, aaguid, transports_json, last_used_at, created_at, updated_at
		FROM passkeys
		ORDER BY created_at DESC
		LIMIT 1000
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.Passkey, 0)
	for rows.Next() {
		item, scanErr := scanPasskey(rows)
		if scanErr != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (s *MySQLStore) GetPasskeyByID(id string) (domain.Passkey, error) {
	return scanPasskey(s.db.QueryRow(`
		SELECT id, user_id, name, credential_id, credential_json, sign_count, aaguid, transports_json, last_used_at, created_at, updated_at
		FROM passkeys WHERE id = ?
	`, id))
}

func (s *MySQLStore) GetPasskeyByCredentialID(credentialID string) (domain.Passkey, error) {
	return scanPasskey(s.db.QueryRow(`
		SELECT id, user_id, name, credential_id, credential_json, sign_count, aaguid, transports_json, last_used_at, created_at, updated_at
		FROM passkeys WHERE credential_id = ?
	`, credentialID))
}

func (s *MySQLStore) CreatePasskey(passkey domain.Passkey) error {
	transportsJSON, _ := json.Marshal(passkey.Transports)
	_, err := s.db.Exec(`
		INSERT INTO passkeys (id, user_id, name, credential_id, credential_json, sign_count, aaguid, transports_json, last_used_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, passkey.ID, passkey.UserID, passkey.Name, passkey.CredentialID, passkey.CredentialJSON, passkey.SignCount, passkey.AAGUID, string(transportsJSON), nullableTime(passkey.LastUsedAt), passkey.CreatedAt, passkey.UpdatedAt)
	return err
}

func (s *MySQLStore) UpdatePasskeyUsage(passkeyID string, signCount uint32, lastUsedAt time.Time, credentialJSON string) error {
	_, err := s.db.Exec(`
		UPDATE passkeys
		SET sign_count = ?, last_used_at = ?, credential_json = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ?
	`, signCount, lastUsedAt, credentialJSON, passkeyID)
	return err
}

func (s *MySQLStore) DeletePasskey(userID, passkeyID string) error {
	result, err := s.db.Exec(`DELETE FROM passkeys WHERE id = ? AND user_id = ?`, passkeyID, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) DeletePasskeys(ids []string) error {
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholder list contains only fixed '?' tokens
		if _, err := s.db.Exec(
			fmt.Sprintf("DELETE FROM passkeys WHERE id IN (%s)", strings.Join(placeholders, ",")),
			args...,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) SavePasskeyRegistrationChallenge(challenge domain.PasskeyRegistrationChallenge) error {
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypePasskeyRegistration,
		UserID:        challenge.UserID,
		PayloadJSON:   challenge.SessionDataJSON,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetPasskeyRegistrationChallenge(token string) (domain.PasskeyRegistrationChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypePasskeyRegistration, true)
	if err != nil {
		return domain.PasskeyRegistrationChallenge{}, err
	}
	return domain.PasskeyRegistrationChallenge{
		Token:           item.Token,
		UserID:          item.UserID,
		SessionDataJSON: item.PayloadJSON,
		ExpiresAt:       item.ExpiresAt,
		CreatedAt:       item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeletePasskeyRegistrationChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypePasskeyRegistration)
}

func (s *MySQLStore) ConsumePasskeyRegistrationChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypePasskeyRegistration, consumedAt)
}

func (s *MySQLStore) ListPasskeyRegistrationChallenges() []domain.PasskeyRegistrationChallenge {
	rows, err := s.listAuthChallenges(authChallengeTypePasskeyRegistration, 1000)
	if err != nil {
		return nil
	}
	items := make([]domain.PasskeyRegistrationChallenge, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.PasskeyRegistrationChallenge{
			Token:           row.Token,
			UserID:          row.UserID,
			SessionDataJSON: row.PayloadJSON,
			ExpiresAt:       row.ExpiresAt,
			CreatedAt:       row.CreatedAt,
		})
	}
	return items
}

func (s *MySQLStore) DeletePasskeyRegistrationChallenges(tokens []string) error {
	return s.deleteAuthChallenges(tokens, authChallengeTypePasskeyRegistration)
}

func (s *MySQLStore) SavePasskeyLoginChallenge(challenge domain.PasskeyLoginChallenge) error {
	return s.saveAuthChallenge(domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: authChallengeTypePasskeyLogin,
		PayloadJSON:   challenge.SessionDataJSON,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	})
}

func (s *MySQLStore) GetPasskeyLoginChallenge(token string) (domain.PasskeyLoginChallenge, error) {
	item, err := s.getAuthChallenge(token, authChallengeTypePasskeyLogin, true)
	if err != nil {
		return domain.PasskeyLoginChallenge{}, err
	}
	return domain.PasskeyLoginChallenge{
		Token:           item.Token,
		SessionDataJSON: item.PayloadJSON,
		ExpiresAt:       item.ExpiresAt,
		CreatedAt:       item.CreatedAt,
	}, nil
}

func (s *MySQLStore) DeletePasskeyLoginChallenge(token string) error {
	return s.deleteAuthChallenge(token, authChallengeTypePasskeyLogin)
}

func (s *MySQLStore) ConsumePasskeyLoginChallenge(token string, consumedAt time.Time) error {
	return s.consumeAuthChallenge(token, authChallengeTypePasskeyLogin, consumedAt)
}

func (s *MySQLStore) ListPasskeyLoginChallenges() []domain.PasskeyLoginChallenge {
	rows, err := s.listAuthChallenges(authChallengeTypePasskeyLogin, 1000)
	if err != nil {
		return nil
	}
	items := make([]domain.PasskeyLoginChallenge, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.PasskeyLoginChallenge{
			Token:           row.Token,
			SessionDataJSON: row.PayloadJSON,
			ExpiresAt:       row.ExpiresAt,
			CreatedAt:       row.CreatedAt,
		})
	}
	return items
}

func (s *MySQLStore) DeletePasskeyLoginChallenges(tokens []string) error {
	return s.deleteAuthChallenges(tokens, authChallengeTypePasskeyLogin)
}

const passkeyUsageActionPrefix = "passkey_usage."

type passkeyUsageLogDetail struct {
	PasskeyID     string `json:"passkey_id"`
	CredentialID  string `json:"credential_id"`
	EventType     string `json:"event_type"`
	SourceIP      string `json:"source_ip"`
	UserAgent     string `json:"user_agent"`
	Result        string `json:"result"`
	FailureReason string `json:"failure_reason,omitempty"`
}

func scanPasskeyUsageLogRow(rows *sql.Rows) (domain.PasskeyUsageLog, error) {
	var id, userID, action, targetID, detailJSON string
	var createdAt time.Time
	if err := rows.Scan(&id, &userID, &action, &targetID, &detailJSON, &createdAt); err != nil {
		return domain.PasskeyUsageLog{}, err
	}
	var detail passkeyUsageLogDetail
	_ = json.Unmarshal([]byte(detailJSON), &detail)
	eventType := detail.EventType
	if eventType == "" {
		eventType = strings.TrimPrefix(action, passkeyUsageActionPrefix)
	}
	passkeyID := detail.PasskeyID
	if passkeyID == "" {
		passkeyID = targetID
	}
	return domain.PasskeyUsageLog{
		ID:            id,
		UserID:        userID,
		PasskeyID:     passkeyID,
		CredentialID:  detail.CredentialID,
		EventType:     eventType,
		SourceIP:      detail.SourceIP,
		UserAgent:     detail.UserAgent,
		Result:        detail.Result,
		FailureReason: detail.FailureReason,
		CreatedAt:     createdAt,
	}, nil
}

func (s *MySQLStore) AppendPasskeyUsageLog(log domain.PasskeyUsageLog) error {
	detail, _ := json.Marshal(passkeyUsageLogDetail{
		PasskeyID:     log.PasskeyID,
		CredentialID:  log.CredentialID,
		EventType:     log.EventType,
		SourceIP:      log.SourceIP,
		UserAgent:     log.UserAgent,
		Result:        log.Result,
		FailureReason: log.FailureReason,
	})
	_, err := s.db.Exec(`
		INSERT INTO user_operation_logs (id, user_id, action, target_id, detail_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, log.ID, log.UserID, passkeyUsageActionPrefix+strings.TrimSpace(log.EventType), log.PasskeyID, string(detail), log.CreatedAt)
	return err
}

func (s *MySQLStore) ListPasskeyUsageLogs() []domain.PasskeyUsageLog {
	rows, err := s.db.Query(`
		SELECT id, user_id, action, target_id, detail_json, created_at
		FROM user_operation_logs
		WHERE action LIKE ? ESCAPE '\\'
		ORDER BY created_at DESC
		LIMIT 1000
	`, escapeLikePattern(passkeyUsageActionPrefix)+"%")
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.PasskeyUsageLog, 0)
	for rows.Next() {
		item, err := scanPasskeyUsageLogRow(rows)
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (s *MySQLStore) ListPasskeyUsageLogsByUser(userID string) []domain.PasskeyUsageLog {
	rows, err := s.db.Query(`
		SELECT id, user_id, action, target_id, detail_json, created_at
		FROM user_operation_logs
		WHERE user_id = ? AND action LIKE ? ESCAPE '\\'
		ORDER BY created_at DESC
		LIMIT 1000
	`, userID, escapeLikePattern(passkeyUsageActionPrefix)+"%")
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.PasskeyUsageLog, 0)
	for rows.Next() {
		item, err := scanPasskeyUsageLogRow(rows)
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (s *MySQLStore) DeletePasskeyUsageLogs(ids []string) error {
	likePrefix := escapeLikePattern(passkeyUsageActionPrefix) + "%"
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, likePrefix)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		// #nosec G201 -- placeholders are generated from slice length; values are bound parameters.
		if _, err := s.db.Exec(
			fmt.Sprintf(`DELETE FROM user_operation_logs WHERE action LIKE ? ESCAPE '\\' AND id IN (%s)`, strings.Join(placeholders, ",")),
			args...,
		); err != nil {
			return err
		}
	}
	return nil
}
