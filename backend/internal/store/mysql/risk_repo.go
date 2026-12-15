package mysql

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/store"
)

func (s *MySQLStore) InsertRiskEvent(event domain.RiskEvent) error {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}
	signals, _ := json.Marshal(event.Signals)
	if _, err := s.db.Exec(`INSERT INTO risk_events
		(id, user_id, event_type, identifier_hash, failure_reason, risk_score, risk_level, action_taken, ip_address, ip_country, ip_region, ip_city, device_fingerprint, device_key_id, client_type, user_agent, signals_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.ID, event.UserID, event.EventType, event.IdentifierHash, event.FailureReason, event.RiskScore, event.RiskLevel, event.ActionTaken, event.IPAddress,
		event.IPCountry, event.IPRegion, event.IPCity, event.DeviceFingerprint, event.DeviceKeyID, event.ClientType, event.UserAgent, string(signals), event.CreatedAt); err != nil {
		return err
	}
	if uid := strings.TrimSpace(event.UserID); uid != "" {
		isLoginSuccess := 0
		if (event.EventType == "login" || event.EventType == "login_success" || event.EventType == "login_allowed") && event.ActionTaken == "allow" {
			isLoginSuccess = 1
		}
		isLoginFailed := 0
		if event.EventType == "login_failed" || event.EventType == "login_blocked" {
			isLoginFailed = 1
		}
		isBlocked := 0
		if event.ActionTaken == "block" {
			isBlocked = 1
		}
		isStepUp := 0
		if event.ActionTaken == "step_up" {
			isStepUp = 1
		}
		isCaptcha := 0
		if event.ActionTaken == "captcha" {
			isCaptcha = 1
		}
		lvl := strings.TrimSpace(event.RiskLevel)
		if lvl == "" {
			lvl = "low"
		}
		initialCompScore := event.RiskScore
		if isLoginFailed*5 > initialCompScore {
			initialCompScore = isLoginFailed * 5
		}
		_, _ = s.db.Exec(`
			INSERT INTO user_risk_summaries (
				user_id, event_count, login_success_count, failed_login_count, blocked_count, step_up_count, captcha_count,
				max_risk_score, comprehensive_score, last_risk_score, last_risk_level, last_event_type, last_action_taken,
				last_ip, last_ip_country, last_ip_region, last_ip_city, last_client_type, last_event_at, updated_at
			) VALUES (?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				event_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), 1, event_count + 1),
				login_success_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(login_success_count), login_success_count + VALUES(login_success_count)),
				failed_login_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(failed_login_count), failed_login_count + VALUES(failed_login_count)),
				blocked_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(blocked_count), blocked_count + VALUES(blocked_count)),
				step_up_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(step_up_count), step_up_count + VALUES(step_up_count)),
				captcha_count = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(captcha_count), captcha_count + VALUES(captcha_count)),
				max_risk_score = IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(max_risk_score), GREATEST(max_risk_score, VALUES(max_risk_score))),
				comprehensive_score = GREATEST(
					IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(max_risk_score), GREATEST(max_risk_score, VALUES(max_risk_score))),
					LEAST(IF(last_event_at IS NULL OR last_event_at < DATE_SUB(VALUES(last_event_at), INTERVAL 30 DAY), VALUES(failed_login_count), failed_login_count + VALUES(failed_login_count)) * 5, 30)
				),
				last_risk_score = VALUES(last_risk_score),
				last_risk_level = VALUES(last_risk_level),
				last_event_type = VALUES(last_event_type),
				last_action_taken = VALUES(last_action_taken),
				last_ip = VALUES(last_ip),
				last_ip_country = VALUES(last_ip_country),
				last_ip_region = VALUES(last_ip_region),
				last_ip_city = VALUES(last_ip_city),
				last_client_type = VALUES(last_client_type),
				last_event_at = VALUES(last_event_at),
				updated_at = VALUES(updated_at)
		`, uid, isLoginSuccess, isLoginFailed, isBlocked, isStepUp, isCaptcha,
			event.RiskScore, initialCompScore, event.RiskScore, lvl, event.EventType, event.ActionTaken,
			event.IPAddress, event.IPCountry, event.IPRegion, event.IPCity, event.ClientType, event.CreatedAt, event.CreatedAt)
	}
	return nil
}

func (s *MySQLStore) ListRiskEvents(page, pageSize int, userID, eventType, level string) ([]domain.RiskEvent, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	userID = strings.TrimSpace(userID)
	eventType = strings.TrimSpace(eventType)
	level = strings.TrimSpace(level)

	var conditions []string
	var args []any
	if userID != "" {
		conditions = append(conditions, "risk_events.user_id = ?")
		args = append(args, userID)
	}
	if eventType != "" {
		conditions = append(conditions, "risk_events.event_type = ?")
		args = append(args, eventType)
	}
	if level != "" {
		conditions = append(conditions, "risk_events.risk_level = ?")
		args = append(args, level)
	}
	where := ""
	if len(conditions) > 0 {
		// #nosec G202 -- conditions are fixed column predicates with '?' placeholders.
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	// #nosec G202 -- where is built from fixed SQL fragments with bound parameters.
	if err := s.db.QueryRow("SELECT COUNT(*) FROM risk_events "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.RiskEvent{}, 0, nil
	}
	// #nosec G202 -- where is built from fixed SQL fragments with bound parameters.
	rows, err := s.db.Query(`SELECT risk_events.id, risk_events.user_id, COALESCE(u.email, ''), COALESCE(u.display_name, ''), risk_events.event_type, risk_events.identifier_hash, risk_events.failure_reason,
		risk_events.risk_score, risk_events.risk_level, risk_events.action_taken, risk_events.ip_address, risk_events.ip_country, risk_events.ip_region,
		risk_events.ip_city, risk_events.device_fingerprint, risk_events.device_key_id, risk_events.client_type, risk_events.user_agent,
		risk_events.signals_json, risk_events.created_at
		FROM (
			SELECT id FROM risk_events `+where+` ORDER BY created_at DESC LIMIT ? OFFSET ?
		) page_ids
		INNER JOIN risk_events ON risk_events.id = page_ids.id
		LEFT JOIN users u ON u.id = risk_events.user_id
		ORDER BY risk_events.created_at DESC`, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	events := []domain.RiskEvent{}
	for rows.Next() {
		event, err := scanRiskEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, event)
	}
	return events, total, rows.Err()
}

func (s *MySQLStore) ListRiskAccountSummaries(page, pageSize int, userID, level string, mediumThreshold, highThreshold, criticalThreshold, scoreWindowDays, failedLoginScoreWeight, failedLoginScoreCap int) ([]domain.RiskAccountSummary, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	userID = strings.TrimSpace(userID)
	level = strings.TrimSpace(level)
	if scoreWindowDays <= 0 {
		scoreWindowDays = 30
	}
	if scoreWindowDays > 365 {
		scoreWindowDays = 365
	}
	if failedLoginScoreWeight < 0 {
		failedLoginScoreWeight = 0
	}
	if failedLoginScoreCap < 0 {
		failedLoginScoreCap = 0
	}
	windowStart := time.Now().UTC().AddDate(0, 0, -scoreWindowDays)

	scoreExpr := `CASE WHEN urs.last_event_at IS NOT NULL AND urs.last_event_at >= ?
		THEN CAST(GREATEST(urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?)) AS SIGNED)
		ELSE 0 END`
	levelExpr := `CASE
		WHEN (` + scoreExpr + `) >= ? THEN 'critical'
		WHEN (` + scoreExpr + `) >= ? THEN 'high'
		WHEN (` + scoreExpr + `) >= ? THEN 'medium'
		WHEN (` + scoreExpr + `) > 0 THEN 'low'
		ELSE 'none'
	END`
	levelArgs := func() []any {
		return []any{
			windowStart, failedLoginScoreWeight, failedLoginScoreCap, criticalThreshold,
			windowStart, failedLoginScoreWeight, failedLoginScoreCap, highThreshold,
			windowStart, failedLoginScoreWeight, failedLoginScoreCap, mediumThreshold,
			windowStart, failedLoginScoreWeight, failedLoginScoreCap,
		}
	}

	// Fast index-driven deferred join for active risk levels (critical/high/medium/low) or default view without scanning 10M users:
	// When level is one of critical/high/medium/low, drive directly from user_risk_summaries using idx_user_risk_summaries_event_score.
	if userID == "" && level != "" && level != "none" {
		minScore := 1
		maxScore := -1
		switch level {
		case "critical":
			minScore = criticalThreshold
		case "high":
			minScore = highThreshold
			maxScore = criticalThreshold - 1
		case "medium":
			minScore = mediumThreshold
			maxScore = highThreshold - 1
		case "low":
			minScore = 1
			maxScore = mediumThreshold - 1
		}
		ursWhere := `WHERE urs.last_event_at >= ? AND GREATEST(urs.comprehensive_score, GREATEST(urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?))) >= ?`
		ursArgs := []any{windowStart, failedLoginScoreWeight, failedLoginScoreCap, minScore}
		if maxScore >= 0 {
			ursWhere += ` AND GREATEST(urs.comprehensive_score, GREATEST(urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?))) <= ?`
			ursArgs = append(ursArgs, failedLoginScoreWeight, failedLoginScoreCap, maxScore)
		}
		var fastTotal int
		// #nosec G202 -- ursWhere uses fixed internal SQL predicates.
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM user_risk_summaries urs INNER JOIN users u ON u.id = urs.user_id `+ursWhere, ursArgs...).Scan(&fastTotal); err != nil {
			return nil, 0, err
		}
		if fastTotal == 0 {
			return []domain.RiskAccountSummary{}, 0, nil
		}
		pageArgs := append([]any{}, ursArgs...)
		pageArgs = append(pageArgs, failedLoginScoreWeight, failedLoginScoreCap, pageSize, (page-1)*pageSize)
		// #nosec G202 -- ursWhere uses fixed internal SQL predicates.
		idRows, err := s.db.Query(`
			SELECT urs.user_id
			FROM user_risk_summaries urs
			INNER JOIN users u ON u.id = urs.user_id
			`+ursWhere+`
			ORDER BY GREATEST(urs.comprehensive_score, GREATEST(urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?))) DESC, urs.last_event_at DESC
			LIMIT ? OFFSET ?
		`, pageArgs...)
		if err != nil {
			return nil, 0, err
		}
		pageUIDs := make([]string, 0, pageSize)
		for idRows.Next() {
			var uid string
			if idRows.Scan(&uid) == nil {
				pageUIDs = append(pageUIDs, uid)
			}
		}
		_ = idRows.Close()
		items, loadErr := s.loadRiskAccountSummariesByUserIDs(pageUIDs, windowStart, mediumThreshold, highThreshold, criticalThreshold, failedLoginScoreWeight, failedLoginScoreCap)
		return items, fastTotal, loadErr
	}

	// Default unfiltered view (userID == "" && level == ""): prioritize active window risk accounts first via index,
	// avoiding 10M-row users filesort by unioning active-risk window page IDs with recent users fallback when needed.
	if userID == "" && level == "" {
		var totalUsers int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers); err != nil {
			return nil, 0, err
		}
		if totalUsers == 0 {
			return []domain.RiskAccountSummary{}, 0, nil
		}
		var activeRiskCount int
		_ = s.db.QueryRow(`
			SELECT COUNT(*)
			FROM user_risk_summaries urs
			INNER JOIN users u ON u.id = urs.user_id
			WHERE urs.last_event_at >= ? AND GREATEST(urs.comprehensive_score, urs.max_risk_score, urs.failed_login_count) > 0
		`, windowStart).Scan(&activeRiskCount)

		offset := (page - 1) * pageSize
		pageUIDs := make([]string, 0, pageSize)
		if offset < activeRiskCount {
			idRows, err := s.db.Query(`
				SELECT urs.user_id
				FROM user_risk_summaries urs
				INNER JOIN users u ON u.id = urs.user_id
				WHERE urs.last_event_at >= ? AND GREATEST(urs.comprehensive_score, urs.max_risk_score, urs.failed_login_count) > 0
				ORDER BY GREATEST(urs.comprehensive_score, GREATEST(urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?))) DESC, urs.last_event_at DESC
				LIMIT ? OFFSET ?
			`, windowStart, failedLoginScoreWeight, failedLoginScoreCap, pageSize, offset)
			if err != nil {
				return nil, 0, err
			}
			for idRows.Next() {
				var uid string
				if idRows.Scan(&uid) == nil {
					pageUIDs = append(pageUIDs, uid)
				}
			}
			_ = idRows.Close()
		}
		if rem := pageSize - len(pageUIDs); rem > 0 {
			zeroOffset := offset - activeRiskCount
			if zeroOffset < 0 {
				zeroOffset = 0
			}
			idRows, err := s.db.Query(`
				SELECT u.id
				FROM users u
				WHERE NOT EXISTS (
					SELECT 1 FROM user_risk_summaries urs
					WHERE urs.user_id = u.id AND urs.last_event_at >= ?
					  AND GREATEST(urs.comprehensive_score, urs.max_risk_score, urs.failed_login_count) > 0
				)
				ORDER BY u.created_at DESC
				LIMIT ? OFFSET ?
			`, windowStart, rem, zeroOffset)
			if err != nil {
				return nil, 0, err
			}
			for idRows.Next() {
				var uid string
				if idRows.Scan(&uid) == nil {
					pageUIDs = append(pageUIDs, uid)
				}
			}
			_ = idRows.Close()
		}
		items, loadErr := s.loadRiskAccountSummariesByUserIDs(pageUIDs, windowStart, mediumThreshold, highThreshold, criticalThreshold, failedLoginScoreWeight, failedLoginScoreCap)
		return items, totalUsers, loadErr
	}
	aggJoinType := "LEFT JOIN"
	var conditions []string
	var whereArgs []any
	if userID != "" {
		conditions = append(conditions, "u.id = ?")
		whereArgs = append(whereArgs, userID)
	}
	if level != "" {
		conditions = append(conditions, "("+levelExpr+") = ?")
		whereArgs = append(whereArgs, levelArgs()...)
		whereArgs = append(whereArgs, level)
	}
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	// #nosec G202 -- aggJoinType, levelExpr and where are fixed internal SQL fragments with bound parameters.
	if err := s.db.QueryRow(`
		SELECT COUNT(*) FROM users u
		`+aggJoinType+` user_risk_summaries urs ON urs.user_id = u.id
		`+where, whereArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []domain.RiskAccountSummary{}, 0, nil
	}

	var queryArgs []any
	queryArgs = append(queryArgs, windowStart, failedLoginScoreWeight, failedLoginScoreCap)
	queryArgs = append(queryArgs, levelArgs()...)
	queryArgs = append(queryArgs, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart)
	queryArgs = append(queryArgs, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart)
	queryArgs = append(queryArgs, whereArgs...)
	queryArgs = append(queryArgs, windowStart, failedLoginScoreWeight, failedLoginScoreCap)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)

	// #nosec G202 -- fixed internal SQL fragments; user inputs are strictly parameterized.
	rows, err := s.db.Query(`
		SELECT
			u.id, u.email, u.display_name, u.role, u.status, u.phone, u.mfa_enabled, u.last_login_at, u.last_device_ip, u.created_at,
			`+scoreExpr+` AS comprehensive_score,
			`+levelExpr+` AS risk_level,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.event_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.login_success_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.failed_login_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.blocked_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.step_up_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.captcha_count, 0) ELSE 0 END,
			(SELECT COUNT(*) FROM device_profiles dp WHERE dp.user_id = u.id AND dp.device_fingerprint <> '__account__'),
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_event_type, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_action_taken, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_country, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_region, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_city, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_client_type, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN urs.last_event_at ELSE NULL END,
			(SELECT MAX(dp.trusted_until) FROM device_profiles dp WHERE dp.user_id = u.id AND dp.device_fingerprint <> '__account__'),
			(SELECT MAX(dp.mitigated_until) FROM device_profiles dp WHERE dp.user_id = u.id AND dp.device_fingerprint <> '__account__'),
			account_trust.mitigated_until,
			COALESCE(account_trust.trust_reason, '')
		FROM users u
		`+aggJoinType+` user_risk_summaries urs ON urs.user_id = u.id
		LEFT JOIN device_profiles account_trust
			ON account_trust.user_id = u.id AND account_trust.device_fingerprint = '__account__'
		`+where+`
		ORDER BY `+scoreExpr+` DESC, COALESCE(urs.last_event_at, u.created_at) DESC
		LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []domain.RiskAccountSummary{}
	for rows.Next() {
		var item domain.RiskAccountSummary
		var lastLoginAt sql.NullTime
		var lastEventAt sql.NullTime
		var trustedUntil sql.NullTime
		var mitigatedUntil sql.NullTime
		var falsePositiveUntil sql.NullTime
		if err := rows.Scan(
			&item.UserID, &item.Email, &item.DisplayName, &item.Role, &item.Status, &item.Phone, &item.MFAEnabled, &lastLoginAt, &item.LastDeviceIP, &item.CreatedAt,
			&item.ComprehensiveScore, &item.RiskLevel, &item.EventCount, &item.LoginSuccessCount, &item.LoginFailureCount, &item.BlockedCount,
			&item.StepUpCount, &item.CaptchaCount, &item.DeviceCount, &item.LastEventType, &item.LastActionTaken, &item.LastIPAddress,
			&item.LastIPCountry, &item.LastIPRegion, &item.LastIPCity, &item.LastClientType, &lastEventAt, &trustedUntil, &mitigatedUntil, &falsePositiveUntil, &item.FalsePositiveNote,
		); err != nil {
			return nil, 0, err
		}
		if lastLoginAt.Valid {
			item.LastLoginAt = &lastLoginAt.Time
		}
		if lastEventAt.Valid {
			item.LastEventAt = &lastEventAt.Time
		}
		if trustedUntil.Valid {
			item.TrustedUntil = &trustedUntil.Time
		}
		if mitigatedUntil.Valid {
			item.MitigatedUntil = &mitigatedUntil.Time
		}
		if falsePositiveUntil.Valid {
			item.FalsePositiveUntil = &falsePositiveUntil.Time
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *MySQLStore) loadRiskAccountSummariesByUserIDs(
	userIDs []string,
	windowStart time.Time,
	mediumThreshold, highThreshold, criticalThreshold, failedLoginScoreWeight, failedLoginScoreCap int,
) ([]domain.RiskAccountSummary, error) {
	if len(userIDs) == 0 {
		return []domain.RiskAccountSummary{}, nil
	}
	placeholders := make([]string, len(userIDs))
	inArgs := make([]any, 0, len(userIDs))
	for i, uid := range userIDs {
		placeholders[i] = "?"
		inArgs = append(inArgs, uid)
	}
	inClause := strings.Join(placeholders, ",")

	type devAgg struct {
		count          int
		trustedUntil   *time.Time
		mitigatedUntil *time.Time
	}
	devMap := make(map[string]devAgg, len(userIDs))
	// #nosec G202 -- inClause consists solely of '?' placeholders.
	if dpRows, err := s.db.Query(`
		SELECT user_id, COUNT(*), MAX(trusted_until), MAX(mitigated_until)
		FROM device_profiles
		WHERE user_id IN (`+inClause+`) AND device_fingerprint <> '__account__'
		GROUP BY user_id
	`, inArgs...); err == nil {
		for dpRows.Next() {
			var uid string
			var cnt int
			var tu, mu sql.NullTime
			if dpRows.Scan(&uid, &cnt, &tu, &mu) == nil {
				var a devAgg
				a.count = cnt
				if tu.Valid {
					t := tu.Time
					a.trustedUntil = &t
				}
				if mu.Valid {
					m := mu.Time
					a.mitigatedUntil = &m
				}
				devMap[uid] = a
			}
		}
		_ = dpRows.Close()
	}

	scoreExpr := `CASE WHEN urs.last_event_at IS NOT NULL AND urs.last_event_at >= ?
		THEN CAST(GREATEST(COALESCE(urs.comprehensive_score, 0), urs.max_risk_score, LEAST(urs.failed_login_count * ?, ?)) AS SIGNED)
		ELSE 0 END`
	var qArgs []any
	qArgs = append(qArgs, windowStart, failedLoginScoreWeight, failedLoginScoreCap)
	qArgs = append(qArgs, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart)
	qArgs = append(qArgs, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart, windowStart)
	qArgs = append(qArgs, inArgs...)

	// #nosec G202 -- inClause and scoreExpr are fixed internal SQL fragments.
	rows, err := s.db.Query(`
		SELECT
			u.id, u.email, u.display_name, u.role, u.status, u.phone, u.mfa_enabled, u.last_login_at, u.last_device_ip, u.created_at,
			`+scoreExpr+` AS comp_score,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.event_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.login_success_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.failed_login_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.blocked_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.step_up_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.captcha_count, 0) ELSE 0 END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_event_type, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_action_taken, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_country, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_region, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_ip_city, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN COALESCE(urs.last_client_type, '') ELSE '' END,
			CASE WHEN urs.last_event_at >= ? THEN urs.last_event_at ELSE NULL END,
			account_trust.mitigated_until,
			COALESCE(account_trust.trust_reason, '')
		FROM users u
		LEFT JOIN user_risk_summaries urs ON urs.user_id = u.id
		LEFT JOIN device_profiles account_trust
			ON account_trust.user_id = u.id AND account_trust.device_fingerprint = '__account__'
		WHERE u.id IN (`+inClause+`)
	`, qArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[string]domain.RiskAccountSummary, len(userIDs))
	for rows.Next() {
		var item domain.RiskAccountSummary
		var lastLoginAt, lastEventAt, falsePositiveUntil sql.NullTime
		if err := rows.Scan(
			&item.UserID, &item.Email, &item.DisplayName, &item.Role, &item.Status, &item.Phone, &item.MFAEnabled, &lastLoginAt, &item.LastDeviceIP, &item.CreatedAt,
			&item.ComprehensiveScore, &item.EventCount, &item.LoginSuccessCount, &item.LoginFailureCount, &item.BlockedCount,
			&item.StepUpCount, &item.CaptchaCount, &item.LastEventType, &item.LastActionTaken, &item.LastIPAddress,
			&item.LastIPCountry, &item.LastIPRegion, &item.LastIPCity, &item.LastClientType, &lastEventAt, &falsePositiveUntil, &item.FalsePositiveNote,
		); err != nil {
			return nil, err
		}
		switch {
		case item.ComprehensiveScore >= criticalThreshold:
			item.RiskLevel = "critical"
		case item.ComprehensiveScore >= highThreshold:
			item.RiskLevel = "high"
		case item.ComprehensiveScore >= mediumThreshold:
			item.RiskLevel = "medium"
		case item.ComprehensiveScore > 0:
			item.RiskLevel = "low"
		default:
			item.RiskLevel = "none"
		}
		if lastLoginAt.Valid {
			item.LastLoginAt = &lastLoginAt.Time
		}
		if lastEventAt.Valid {
			item.LastEventAt = &lastEventAt.Time
		}
		if falsePositiveUntil.Valid {
			item.FalsePositiveUntil = &falsePositiveUntil.Time
		}
		if da, ok := devMap[item.UserID]; ok {
			item.DeviceCount = da.count
			item.TrustedUntil = da.trustedUntil
			item.MitigatedUntil = da.mitigatedUntil
		}
		byID[item.UserID] = item
	}
	ordered := make([]domain.RiskAccountSummary, 0, len(userIDs))
	for _, uid := range userIDs {
		if it, ok := byID[uid]; ok {
			ordered = append(ordered, it)
		}
	}
	return ordered, rows.Err()
}

func (s *MySQLStore) DeleteRiskEvents(startAt, endAt *time.Time) (int64, error) {
	query := "DELETE FROM risk_events"
	args := []any{}
	if startAt != nil || endAt != nil {
		conditions := []string{}
		if startAt != nil {
			conditions = append(conditions, "created_at >= ?")
			args = append(args, *startAt)
		}
		if endAt != nil {
			conditions = append(conditions, "created_at <= ?")
			args = append(args, *endAt)
		}
		// #nosec G202 -- conditions are fixed SQL fragments selected by nil checks; times are bound as parameters.
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " LIMIT 5000"
	var total int64
	for {
		result, err := s.db.Exec(query, args...)
		if err != nil {
			return total, err
		}
		affected, err := result.RowsAffected()
		total += affected
		if err != nil || affected < 5000 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	return total, nil
}

func scanRiskEvent(scanner interface{ Scan(dest ...any) error }) (domain.RiskEvent, error) {
	var event domain.RiskEvent
	var raw string
	err := scanner.Scan(&event.ID, &event.UserID, &event.Email, &event.DisplayName, &event.EventType, &event.IdentifierHash, &event.FailureReason, &event.RiskScore, &event.RiskLevel, &event.ActionTaken,
		&event.IPAddress, &event.IPCountry, &event.IPRegion, &event.IPCity, &event.DeviceFingerprint, &event.DeviceKeyID,
		&event.ClientType, &event.UserAgent, &raw, &event.CreatedAt)
	if err != nil {
		return domain.RiskEvent{}, err
	}
	_ = json.Unmarshal([]byte(raw), &event.Signals)
	return event, nil
}

func (s *MySQLStore) CountRiskEventsSince(eventType, identifierHash, ip string, since time.Time) (int, error) {
	conditions := []string{"event_type = ?", "created_at >= ?"}
	args := []any{eventType, since}
	if trimmedIP := strings.TrimSpace(ip); trimmedIP != "" {
		conditions = append(conditions, "ip_address = ?")
		args = append(args, trimmedIP)
	}
	if trimmedHash := strings.TrimSpace(identifierHash); trimmedHash != "" {
		conditions = append(conditions, "identifier_hash = ?")
		args = append(args, trimmedHash)
	}
	var count int
	// #nosec G202 -- conditions are fixed column predicates with '?' placeholders.
	err := s.db.QueryRow(`SELECT COUNT(*) FROM risk_events WHERE `+strings.Join(conditions, " AND "), args...).Scan(&count)
	return count, err
}

func (s *MySQLStore) UpsertDeviceProfile(profile domain.DeviceProfile) error {
	if profile.ID == "" {
		profile.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	if profile.FirstSeenAt.IsZero() {
		profile.FirstSeenAt = now
	}
	if profile.LastSeenAt.IsZero() {
		profile.LastSeenAt = now
	}
	_, err := s.db.Exec(`INSERT INTO device_profiles
		(id, user_id, device_fingerprint, device_key_id, client_type, first_ip, last_ip, first_seen_at, last_seen_at, last_risk_score, last_risk_level, blocked_at, trusted_until, mitigated_until, trust_reason, trust_updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE device_key_id=VALUES(device_key_id), client_type=VALUES(client_type), last_ip=VALUES(last_ip),
		last_seen_at=VALUES(last_seen_at), last_risk_score=VALUES(last_risk_score), last_risk_level=VALUES(last_risk_level), blocked_at=VALUES(blocked_at)`,
		profile.ID, profile.UserID, profile.DeviceFingerprint, profile.DeviceKeyID, profile.ClientType, profile.FirstIP, profile.LastIP,
		profile.FirstSeenAt, profile.LastSeenAt, profile.LastRiskScore, profile.LastRiskLevel, profile.BlockedAt, profile.TrustedUntil, profile.MitigatedUntil, profile.TrustReason, profile.TrustUpdatedBy)
	return err
}

func (s *MySQLStore) GetDeviceProfile(userID, fingerprint string) (domain.DeviceProfile, error) {
	var p domain.DeviceProfile
	err := s.db.QueryRow(`SELECT id, user_id, device_fingerprint, device_key_id, client_type, first_ip, last_ip, first_seen_at, last_seen_at,
		last_risk_score, last_risk_level, blocked_at, trusted_until, mitigated_until, trust_reason, trust_updated_by FROM device_profiles WHERE user_id = ? AND device_fingerprint = ?`, userID, fingerprint).
		Scan(&p.ID, &p.UserID, &p.DeviceFingerprint, &p.DeviceKeyID, &p.ClientType, &p.FirstIP, &p.LastIP, &p.FirstSeenAt, &p.LastSeenAt, &p.LastRiskScore, &p.LastRiskLevel, &p.BlockedAt, &p.TrustedUntil, &p.MitigatedUntil, &p.TrustReason, &p.TrustUpdatedBy)
	if err == sql.ErrNoRows {
		return domain.DeviceProfile{}, store.ErrNotFound
	}
	return p, err
}

func (s *MySQLStore) CountUserDevicesSince(userID string, since time.Time) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM device_profiles WHERE user_id = ? AND device_fingerprint <> '__account__' AND last_seen_at >= ?`, userID, since).Scan(&count)
	return count, err
}

func (s *MySQLStore) TrustDevice(userID, fingerprint, reason, updatedBy string, trustedUntil, mitigatedUntil *time.Time) error {
	now := time.Now().UTC()
	if fingerprint = strings.TrimSpace(fingerprint); fingerprint == "" {
		return nil
	}
	_, err := s.db.Exec(`INSERT INTO device_profiles
		(id, user_id, device_fingerprint, first_seen_at, last_seen_at, trusted_until, mitigated_until, trust_reason, trust_updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE trusted_until=VALUES(trusted_until), mitigated_until=VALUES(mitigated_until), trust_reason=VALUES(trust_reason), trust_updated_by=VALUES(trust_updated_by), last_seen_at=VALUES(last_seen_at)`,
		uuid.NewString(), strings.TrimSpace(userID), fingerprint, now, now, trustedUntil, mitigatedUntil, strings.TrimSpace(reason), strings.TrimSpace(updatedBy))
	return err
}

func (s *MySQLStore) ClearUserRiskProfile(userID string) error {
	now := time.Now().UTC()
	uid := strings.TrimSpace(userID)
	_, err := s.db.Exec(`INSERT INTO device_profiles
		(id, user_id, device_fingerprint, first_seen_at, last_seen_at, profile_reset_at, trust_reason, trust_updated_by)
		VALUES (?, ?, '__account__', ?, ?, ?, 'admin_reset_profile', '')
		ON DUPLICATE KEY UPDATE profile_reset_at=VALUES(profile_reset_at), last_seen_at=VALUES(last_seen_at)`,
		uuid.NewString(), uid, now, now, now)
	if err == nil && uid != "" {
		_, _ = s.db.Exec(`DELETE FROM user_risk_summaries WHERE user_id = ?`, uid)
	}
	return err
}

func (s *MySQLStore) SetUserRiskFalsePositive(userID, note string, until time.Time) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`INSERT INTO device_profiles
		(id, user_id, device_fingerprint, first_seen_at, last_seen_at, mitigated_until, trust_reason, trust_updated_by)
		VALUES (?, ?, '__account__', ?, ?, ?, ?, '')
		ON DUPLICATE KEY UPDATE mitigated_until=VALUES(mitigated_until), trust_reason=VALUES(trust_reason), last_seen_at=VALUES(last_seen_at)`,
		uuid.NewString(), strings.TrimSpace(userID), now, now, until, strings.TrimSpace(note))
	return err
}

func (s *MySQLStore) GetUserRiskFalsePositiveUntil(userID string, now time.Time) (*time.Time, error) {
	var until time.Time
	err := s.db.QueryRow(`SELECT mitigated_until FROM device_profiles
		WHERE user_id = ? AND device_fingerprint = '__account__' AND mitigated_until IS NOT NULL AND mitigated_until > ?`,
		strings.TrimSpace(userID), now).Scan(&until)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &until, nil
}

func (s *MySQLStore) InsertLoginHistory(history domain.LoginHistory) error {
	if history.ID == "" {
		history.ID = uuid.NewString()
	}
	if history.CreatedAt.IsZero() {
		history.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`INSERT INTO login_history
		(id, user_id, ip_address, ip_country, ip_region, ip_city, device_fingerprint, device_key_id, client_type, risk_score, risk_level, success, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		history.ID, history.UserID, history.IPAddress, history.IPCountry, history.IPRegion, history.IPCity, history.DeviceFingerprint,
		history.DeviceKeyID, history.ClientType, history.RiskScore, history.RiskLevel, history.Success, history.CreatedAt)
	return err
}

func (s *MySQLStore) GetLastLoginHistory(userID string) (domain.LoginHistory, error) {
	var h domain.LoginHistory
	err := s.db.QueryRow(`SELECT id, user_id, ip_address, ip_country, ip_region, ip_city, device_fingerprint, device_key_id, client_type,
		risk_score, risk_level, success, created_at FROM login_history WHERE user_id = ? AND success = 1 ORDER BY created_at DESC LIMIT 1`, userID).
		Scan(&h.ID, &h.UserID, &h.IPAddress, &h.IPCountry, &h.IPRegion, &h.IPCity, &h.DeviceFingerprint, &h.DeviceKeyID, &h.ClientType, &h.RiskScore, &h.RiskLevel, &h.Success, &h.CreatedAt)
	if err == sql.ErrNoRows {
		return domain.LoginHistory{}, store.ErrNotFound
	}
	return h, err
}

func (s *MySQLStore) ListRecentSuccessfulLogins(userID string, since time.Time, limit int) ([]domain.LoginHistory, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	rows, err := s.db.Query(`SELECT id, user_id, ip_address, ip_country, ip_region, ip_city, device_fingerprint, device_key_id, client_type,
		risk_score, risk_level, success, created_at FROM login_history
		WHERE user_id = ? AND success = 1 AND created_at >= ?
		ORDER BY created_at DESC LIMIT ?`, strings.TrimSpace(userID), since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.LoginHistory{}
	for rows.Next() {
		var h domain.LoginHistory
		if err := rows.Scan(&h.ID, &h.UserID, &h.IPAddress, &h.IPCountry, &h.IPRegion, &h.IPCity, &h.DeviceFingerprint, &h.DeviceKeyID, &h.ClientType, &h.RiskScore, &h.RiskLevel, &h.Success, &h.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *MySQLStore) CountFailedLogins(identifierHash, ip string, since time.Time) (int, error) {
	conditions := []string{"event_type = 'login_failed'", "created_at >= ?"}
	args := []any{since}
	if trimmedIP := strings.TrimSpace(ip); trimmedIP != "" {
		conditions = append(conditions, "ip_address = ?")
		args = append(args, trimmedIP)
	}
	if trimmedHash := strings.TrimSpace(identifierHash); trimmedHash != "" {
		conditions = append(conditions, "identifier_hash = ?")
		args = append(args, trimmedHash)
	}
	var count int
	// #nosec G202 -- conditions are fixed column predicates with '?' placeholders.
	err := s.db.QueryRow(`SELECT COUNT(*) FROM risk_events WHERE `+strings.Join(conditions, " AND "), args...).Scan(&count)
	return count, err
}

func (s *MySQLStore) AddIPBlacklist(entry domain.IPBlacklistEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.NewString()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.Exec(`INSERT INTO ip_blacklist (id, ip_address, reason, created_by, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE reason=VALUES(reason), created_by=VALUES(created_by), created_at=VALUES(created_at), expires_at=VALUES(expires_at)`,
		entry.ID, entry.IPAddress, entry.Reason, entry.CreatedBy, entry.CreatedAt, entry.ExpiresAt)
	return err
}

func (s *MySQLStore) RemoveIPBlacklist(ip string) error {
	_, err := s.db.Exec("DELETE FROM ip_blacklist WHERE ip_address = ?", ip)
	return err
}

func (s *MySQLStore) IsIPBlacklisted(ip string, now time.Time) (domain.IPBlacklistEntry, bool, error) {
	var entry domain.IPBlacklistEntry
	err := s.db.QueryRow(`SELECT id, ip_address, reason, created_by, created_at, expires_at FROM ip_blacklist
		WHERE ip_address = ? AND (expires_at IS NULL OR expires_at > ?)`, ip, now).
		Scan(&entry.ID, &entry.IPAddress, &entry.Reason, &entry.CreatedBy, &entry.CreatedAt, &entry.ExpiresAt)
	if err == sql.ErrNoRows {
		return domain.IPBlacklistEntry{}, false, nil
	}
	return entry, err == nil, err
}

func (s *MySQLStore) ListIPBlacklist() ([]domain.IPBlacklistEntry, error) {
	rows, err := s.db.Query(`SELECT id, ip_address, reason, created_by, created_at, expires_at FROM ip_blacklist ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.IPBlacklistEntry{}
	for rows.Next() {
		var item domain.IPBlacklistEntry
		if err := rows.Scan(&item.ID, &item.IPAddress, &item.Reason, &item.CreatedBy, &item.CreatedAt, &item.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *MySQLStore) CountRiskEventsByLevel(since time.Time) (map[string]int, error) {
	rows, err := s.db.Query(`SELECT risk_level, COUNT(*) FROM risk_events WHERE created_at >= ? GROUP BY risk_level`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int{}
	for rows.Next() {
		var level string
		var count int
		if err := rows.Scan(&level, &count); err != nil {
			return nil, err
		}
		result[level] = count
	}
	return result, rows.Err()
}
