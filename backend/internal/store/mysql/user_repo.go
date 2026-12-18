package mysql

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func marshalOrgCreationApp(app *domain.OrgCreationApplication) any {
	if app == nil || strings.TrimSpace(app.Status) == "" {
		return nil
	}
	raw, err := json.Marshal(app)
	if err != nil {
		return nil
	}
	return string(raw)
}

func marshalRecoveryCodeHashes(hashes []string) any {
	if len(hashes) == 0 {
		return nil
	}
	raw, err := json.Marshal(hashes)
	if err != nil {
		return nil
	}
	return string(raw)
}

func extractOrgCreationAppStatus(app *domain.OrgCreationApplication) string {
	if app == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(app.Status))
}

func (s *MySQLStore) CreateUser(user domain.User) error {
	authVersion := user.AuthVersion
	if authVersion < 1 {
		authVersion = 1
	}
	if user.AccountType == "" {
		user.AccountType = domain.AccountTypePersonal
	}
	if user.AccountType == domain.AccountTypePersonal && !user.EmailUnverified {
		user.EmailVerified = true
	}
	if user.Status != domain.UserFrozen {
		user.FreezeSource = ""
	}
	_, err := s.db.Exec(`
		INSERT INTO users (id, country, gender, preferred_locale, email, email_verified, phone, display_name, avatar_url, password_hash, role, account_type, home_org_id, can_create_org, org_creation_status, org_creation_application_json, status, freeze_reason, freeze_source, mfa_enabled, mfa_method, mfa_secret, mfa_recovery_codes_json, totp_last_step, announcement_enabled, announcement_content, auth_version, password_changed_at, last_login_at, last_device_ip, deletion_requested_at, deletion_scheduled_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, user.ID, user.Country, user.Gender, user.PreferredLocale, user.Email, user.EmailVerified, user.Phone, user.DisplayName, strings.TrimSpace(user.AvatarURL), user.Password, user.Role, user.AccountType, user.HomeOrgID, user.CanCreateOrg, extractOrgCreationAppStatus(user.OrgCreationApplication), marshalOrgCreationApp(user.OrgCreationApplication), user.Status, user.FreezeReason, user.FreezeSource, user.MFAEnabled, user.MFAMethod, user.MFASecret, marshalRecoveryCodeHashes(user.MFARecoveryCodeHashes), user.TOTPLastStep, user.AnnouncementEnabled, user.AnnouncementContent, authVersion, nullableTime(user.PasswordChangedAt), nullableTime(user.LastLoginAt), user.LastDeviceIP, nullableTime(user.DeletionRequestedAt), nullableTime(user.DeletionScheduledAt), user.CreatedAt, user.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("user already exists")
		}
		return err
	}
	return nil
}

func (s *MySQLStore) FindUserByEmail(email string) (domain.User, error) {
	return scanUser(s.db.QueryRow(`SELECT `+userSelectColumns+` FROM users WHERE email = ?`, email))
}

func (s *MySQLStore) FindUserByPhone(phone string) (domain.User, error) {
	return scanUser(s.db.QueryRow(`SELECT `+userSelectColumns+` FROM users WHERE phone = ? AND phone <> ''`, phone))
}

func (s *MySQLStore) GetUser(id string) (domain.User, error) {
	return scanUser(s.db.QueryRow(`SELECT `+userSelectColumns+` FROM users WHERE id = ?`, id))
}

func (s *MySQLStore) GetUsersByIDs(ids []string) (map[string]domain.User, error) {
	out := make(map[string]domain.User)
	if len(ids) == 0 {
		return out, nil
	}
	for _, chunk := range chunkStrings(ids, defaultSQLInBatchSize) {
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		// #nosec G202 -- placeholders are fixed '?' markers.
		rows, err := s.db.Query(`SELECT `+userSelectColumns+` FROM users WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			u, scanErr := scanUser(rows)
			if scanErr != nil {
				_ = rows.Close()
				return nil, scanErr
			}
			out[u.ID] = u
		}
		_ = rows.Close()
	}
	return out, nil
}

func (s *MySQLStore) ListUsers() []domain.User {
	rows, err := s.db.Query(`SELECT ` + userSelectColumns + ` FROM users ORDER BY created_at DESC`)
	if err != nil {
		return []domain.User{}
	}
	defer rows.Close()

	items := []domain.User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err == nil {
			items = append(items, user)
		}
	}
	return items
}

func (s *MySQLStore) ListUsersPaginated(page, pageSize int, emailKeyword, statusFilter, userID, accountTypeFilter string) ([]domain.User, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	whereParts := []string{"1 = 1"}
	args := make([]any, 0, 5)

	normalizedKeyword := strings.ToLower(strings.TrimSpace(emailKeyword))
	if normalizedKeyword != "" {
		whereParts = append(whereParts, `email LIKE ? ESCAPE '\\'`)
		args = append(args, "%"+escapeLikePattern(normalizedKeyword)+"%")
	}

	normalizedUserID := strings.TrimSpace(userID)
	if normalizedUserID != "" {
		whereParts = append(whereParts, "id = ?")
		args = append(args, normalizedUserID)
	}

	normalizedStatus := strings.ToLower(strings.TrimSpace(statusFilter))
	if normalizedStatus != "" && normalizedStatus != "all" {
		if normalizedStatus == "deleting" {
			whereParts = append(whereParts, "deletion_scheduled_at IS NOT NULL")
		} else {
			whereParts = append(whereParts, "status = ? AND deletion_scheduled_at IS NULL")
			args = append(args, normalizedStatus)
		}
	}

	normalizedAccountType := strings.ToLower(strings.TrimSpace(accountTypeFilter))
	switch normalizedAccountType {
	case string(domain.AccountTypeManaged):
		whereParts = append(whereParts, "account_type = ?")
		args = append(args, string(domain.AccountTypeManaged))
	case string(domain.AccountTypePersonal):
		whereParts = append(whereParts, "(account_type = ? OR account_type = '' OR account_type IS NULL)")
		args = append(args, string(domain.AccountTypePersonal))
	}

	whereClause := strings.Join(whereParts, " AND ")
	var total int
	if err := s.db.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM users WHERE %s", whereClause),
		args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := s.db.Query(fmt.Sprintf(`
		SELECT %s
		FROM users
		WHERE %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, userSelectColumns, whereClause), queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.User, 0, pageSize)
	for rows.Next() {
		user, scanErr := scanUser(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, user)
	}
	return items, total, nil
}

func (s *MySQLStore) CountUsers(statusFilter string) (int, error) {
	whereParts := []string{"1 = 1"}
	args := make([]any, 0, 1)

	normalizedStatus := strings.ToLower(strings.TrimSpace(statusFilter))
	if normalizedStatus != "" && normalizedStatus != "all" {
		if normalizedStatus == "deleting" {
			whereParts = append(whereParts, "deletion_scheduled_at IS NOT NULL")
		} else {
			whereParts = append(whereParts, "status = ? AND deletion_scheduled_at IS NULL")
			args = append(args, normalizedStatus)
		}
	}

	var total int
	if err := s.db.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM users WHERE %s", strings.Join(whereParts, " AND ")),
		args...,
	).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *MySQLStore) UpdateUser(user domain.User) error {
	authVersion := user.AuthVersion
	if authVersion < 1 {
		authVersion = 1
	}
	if user.AccountType == "" {
		user.AccountType = domain.AccountTypePersonal
	}
	if user.Status != domain.UserFrozen {
		user.FreezeSource = ""
	}
	_, err := s.db.Exec(`
		UPDATE users
		SET country = ?, gender = ?, preferred_locale = ?, email = ?, email_verified = ?, phone = ?, display_name = ?, password_hash = ?, role = ?, account_type = ?, home_org_id = ?, can_create_org = ?, org_creation_status = ?, org_creation_application_json = ?, status = ?, freeze_reason = ?, freeze_source = ?, mfa_enabled = ?, mfa_method = ?, mfa_secret = ?, mfa_recovery_codes_json = ?, totp_last_step = ?, auth_version = ?, password_changed_at = ?, last_login_at = ?, last_device_ip = ?, deletion_requested_at = ?, deletion_scheduled_at = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ?
	`, user.Country, user.Gender, user.PreferredLocale, user.Email, user.EmailVerified, user.Phone, user.DisplayName, user.Password, user.Role, user.AccountType, user.HomeOrgID, user.CanCreateOrg, extractOrgCreationAppStatus(user.OrgCreationApplication), marshalOrgCreationApp(user.OrgCreationApplication), user.Status, user.FreezeReason, user.FreezeSource, user.MFAEnabled, user.MFAMethod, user.MFASecret, marshalRecoveryCodeHashes(user.MFARecoveryCodeHashes), user.TOTPLastStep, authVersion, nullableTime(user.PasswordChangedAt), nullableTime(user.LastLoginAt), user.LastDeviceIP, nullableTime(user.DeletionRequestedAt), nullableTime(user.DeletionScheduledAt), user.ID)
	return err
}

func (s *MySQLStore) ClaimUserTOTPStep(userID string, step int64) (bool, error) {
	if strings.TrimSpace(userID) == "" || step <= 0 {
		return false, nil
	}
	res, err := s.db.Exec(`
		UPDATE users
		SET totp_last_step = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ? AND COALESCE(totp_last_step, 0) < ?
	`, step, strings.TrimSpace(userID), step)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}

func (s *MySQLStore) ConsumeUserMFARecoveryCode(userID, codeHash string) (int, error) {
	userID = strings.TrimSpace(userID)
	codeHash = strings.TrimSpace(codeHash)
	if userID == "" || codeHash == "" {
		return 0, ErrNotFound
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var raw sql.NullString
	if err := tx.QueryRow(`SELECT mfa_recovery_codes_json FROM users WHERE id = ? FOR UPDATE`, userID).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrNotFound
		}
		return 0, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return 0, ErrNotFound
	}
	var hashes []string
	if err := json.Unmarshal([]byte(raw.String), &hashes); err != nil || len(hashes) == 0 {
		return 0, ErrNotFound
	}
	next := make([]string, 0, len(hashes))
	matched := false
	for _, h := range hashes {
		if !matched && h == codeHash {
			matched = true
			continue
		}
		next = append(next, h)
	}
	if !matched {
		return 0, ErrNotFound
	}
	if _, err := tx.Exec(`UPDATE users SET mfa_recovery_codes_json = ?, updated_at = UTC_TIMESTAMP() WHERE id = ?`, marshalRecoveryCodeHashes(next), userID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(next), nil
}

func (s *MySQLStore) UpdateUserAvatar(userID, avatarURL string) error {
	result, err := s.db.Exec(`UPDATE users SET avatar_url = ?, updated_at = UTC_TIMESTAMP() WHERE id = ?`, strings.TrimSpace(avatarURL), strings.TrimSpace(userID))
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var count int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, strings.TrimSpace(userID)).Scan(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func (s *MySQLStore) UpdateUserLastLogin(userID, ip string, loginAt time.Time) error {
	_, err := s.db.Exec(`
		UPDATE users
		SET last_login_at = ?, last_device_ip = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ?
	`, loginAt.UTC(), strings.TrimSpace(ip), strings.TrimSpace(userID))
	return err
}

func (s *MySQLStore) HasOtherActivePlatformAdmin(excludeUserID string) (bool, error) {
	var exists int
	err := s.db.QueryRow(`
		SELECT 1
		FROM users u
		WHERE u.id <> ?
		  AND u.status = 'active'
		  AND u.deletion_scheduled_at IS NULL
		  AND (
			EXISTS (
				SELECT 1
				FROM role_bindings rb
				INNER JOIN roles r ON r.id = rb.role_id
				WHERE rb.scope = 'platform'
				  AND rb.org_id = ''
				  AND rb.subject_type = 'user'
				  AND rb.subject_id = u.id
				  AND r.code = 'platform_super_admin'
			)
			OR (
				u.role = 'admin'
				AND NOT EXISTS (
					SELECT 1 FROM role_bindings rb2
					WHERE rb2.scope = 'platform' AND rb2.org_id = ''
				)
			)
		  )
		LIMIT 1
	`, strings.TrimSpace(excludeUserID)).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return exists == 1, nil
}

func (s *MySQLStore) UpdateUserAnnouncement(userID string, enabled bool, content string) error {
	_, err := s.db.Exec(`UPDATE users SET announcement_enabled = ?, announcement_content = ?, updated_at = UTC_TIMESTAMP() WHERE id = ?`, enabled, strings.TrimSpace(content), strings.TrimSpace(userID))
	return err
}

func (s *MySQLStore) MarkManagedOrgUsersEmailVerifiedByDomains(orgID string, domains []string) error {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" || len(domains) == 0 {
		return nil
	}
	conditions := make([]string, 0, len(domains))
	args := make([]any, 0, len(domains)+1)
	args = append(args, orgID)
	for _, rawDomain := range domains {
		d := strings.ToLower(strings.TrimSpace(rawDomain))
		if d == "" {
			continue
		}
		conditions = append(conditions, `email LIKE ? ESCAPE '\\'`)
		args = append(args, "%@"+escapeLikePattern(d))
	}
	if len(conditions) == 0 {
		return nil
	}
	// #nosec G202 -- conditions are fixed parameterized LIKE predicates.
	_, err := s.db.Exec(`
		UPDATE users
		SET email_verified = 1, updated_at = UTC_TIMESTAMP()
		WHERE account_type = 'managed' AND home_org_id = ? AND email_verified = 0
		  AND (`+strings.Join(conditions, " OR ")+`)
	`, args...)
	return err
}

func (s *MySQLStore) UpdateUserOrgCreationApplication(userID string, canCreateOrg bool, app *domain.OrgCreationApplication) error {
	res, err := s.db.Exec(`
		UPDATE users
		SET can_create_org = ?, org_creation_status = ?, org_creation_application_json = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ?
	`, canCreateOrg, extractOrgCreationAppStatus(app), marshalOrgCreationApp(app), strings.TrimSpace(userID))
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		var count int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, strings.TrimSpace(userID)).Scan(&count)
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

func (s *MySQLStore) UpdateUserAndInvalidateAuth(user domain.User) error {
	authVersion := user.AuthVersion
	if authVersion < 1 {
		authVersion = 1
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var currentEmail string
	var currentPhone string
	if err := tx.QueryRow(`SELECT email, phone FROM users WHERE id = ? FOR UPDATE`, user.ID).Scan(&currentEmail, &currentPhone); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}

	if user.AccountType == "" {
		user.AccountType = domain.AccountTypePersonal
	}
	if user.Status != domain.UserFrozen {
		user.FreezeSource = ""
	}
	if _, err := tx.Exec(`
		UPDATE users
		SET country = ?, gender = ?, preferred_locale = ?, email = ?, email_verified = ?, phone = ?, display_name = ?, password_hash = ?, role = ?, account_type = ?, home_org_id = ?, can_create_org = ?, org_creation_status = ?, org_creation_application_json = ?, status = ?, freeze_reason = ?, freeze_source = ?, mfa_enabled = ?, mfa_method = ?, mfa_secret = ?, mfa_recovery_codes_json = ?, totp_last_step = ?, auth_version = ?, password_changed_at = ?, last_login_at = ?, last_device_ip = ?, deletion_requested_at = ?, deletion_scheduled_at = ?, updated_at = UTC_TIMESTAMP()
		WHERE id = ?
	`, user.Country, user.Gender, user.PreferredLocale, user.Email, user.EmailVerified, user.Phone, user.DisplayName, user.Password, user.Role, user.AccountType, user.HomeOrgID, user.CanCreateOrg, extractOrgCreationAppStatus(user.OrgCreationApplication), marshalOrgCreationApp(user.OrgCreationApplication), user.Status, user.FreezeReason, user.FreezeSource, user.MFAEnabled, user.MFAMethod, user.MFASecret, marshalRecoveryCodeHashes(user.MFARecoveryCodeHashes), user.TOTPLastStep, authVersion, nullableTime(user.PasswordChangedAt), nullableTime(user.LastLoginAt), user.LastDeviceIP, nullableTime(user.DeletionRequestedAt), nullableTime(user.DeletionScheduledAt), user.ID); err != nil {
		return err
	}

	statements := []struct {
		query string
		args  []any
	}{
		{query: `DELETE FROM sessions WHERE user_id = ?`, args: []any{user.ID}},
		{query: `UPDATE refresh_tokens SET revoked = 1, revoked_at = UTC_TIMESTAMP() WHERE user_id = ? AND revoked = 0`, args: []any{user.ID}},
		{query: `DELETE FROM auth_challenges WHERE user_id = ?`, args: []any{user.ID}},
		{query: `DELETE FROM magic_link_challenges WHERE user_id = ?`, args: []any{user.ID}},
		{query: `DELETE FROM authorization_codes WHERE user_id = ?`, args: []any{user.ID}},
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt.query, stmt.args...); err != nil {
			return err
		}
	}
	emailTargets := map[string]struct{}{}
	for _, email := range []string{currentEmail, user.Email} {
		normalized := strings.ToLower(strings.TrimSpace(email))
		if normalized == "" {
			continue
		}
		if _, exists := emailTargets[normalized]; exists {
			continue
		}
		emailTargets[normalized] = struct{}{}
		if _, err := tx.Exec(`DELETE FROM verification_codes WHERE channel = 'email' AND target = ?`, normalized); err != nil {
			return err
		}
	}
	phoneTargets := map[string]struct{}{}
	for _, phone := range []string{currentPhone, user.Phone} {
		normalized := strings.TrimSpace(phone)
		if normalized == "" {
			continue
		}
		if _, exists := phoneTargets[normalized]; exists {
			continue
		}
		phoneTargets[normalized] = struct{}{}
		if _, err := tx.Exec(`DELETE FROM verification_codes WHERE channel = 'sms' AND target = ?`, normalized); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) DeleteUser(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var email string
	var userRole string
	var userStatus string
	if err := tx.QueryRow(`SELECT email, role, status FROM users WHERE id = ? FOR UPDATE`, id).Scan(&email, &userRole, &userStatus); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	var targetIsSuperAdmin int
	err = tx.QueryRow(`
		SELECT 1
		FROM users u
		WHERE u.id = ?
		  AND u.status = 'active'
		  AND (
			EXISTS (
				SELECT 1 FROM role_bindings rb
				INNER JOIN roles r ON r.id = rb.role_id
				WHERE rb.scope = 'platform' AND rb.org_id = '' AND rb.subject_type = 'user' AND rb.subject_id = u.id AND r.code = 'platform_super_admin'
			)
			OR (
				u.role = 'admin'
				AND NOT EXISTS (
					SELECT 1 FROM role_bindings rb2
					WHERE rb2.scope = 'platform' AND rb2.org_id = ''
				)
			)
		  )
		LIMIT 1
	`, id).Scan(&targetIsSuperAdmin)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil && targetIsSuperAdmin == 1 {
		var otherAdmin int
		err := tx.QueryRow(`
			SELECT 1
			FROM users u
			WHERE u.id <> ?
			  AND u.status = 'active'
			  AND u.deletion_scheduled_at IS NULL
			  AND (
				EXISTS (
					SELECT 1 FROM role_bindings rb
					INNER JOIN roles r ON r.id = rb.role_id
					WHERE rb.scope = 'platform' AND rb.org_id = '' AND rb.subject_type = 'user' AND rb.subject_id = u.id AND r.code = 'platform_super_admin'
				)
				OR (
					u.role = 'admin'
					AND NOT EXISTS (
						SELECT 1 FROM role_bindings rb2
						WHERE rb2.scope = 'platform' AND rb2.org_id = ''
					)
				)
			  )
			LIMIT 1
		`, id).Scan(&otherAdmin)
		if err == sql.ErrNoRows {
			return fmt.Errorf("cannot delete the last active platform super administrator")
		}
		if err != nil {
			return err
		}
	}
	var ownedOrgCount int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM organizations WHERE owner_user_id = ?`, id).Scan(&ownedOrgCount); err != nil {
		return err
	}
	if ownedOrgCount > 0 {
		return fmt.Errorf("cannot delete user who still owns organizations")
	}

	// Transfer org-scoped apps and groups created by this user to their respective organization owner;
	// only cascade-delete personal apps without an org_id.
	if _, err := tx.Exec(`
		UPDATE client_apps c
		INNER JOIN organizations o ON o.id = c.org_id
		SET c.owner_user_id = o.owner_user_id
		WHERE c.owner_user_id = ? AND c.org_id <> ''
	`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		UPDATE org_groups g
		INNER JOIN organizations o ON o.id = g.org_id
		SET g.owner_user_id = o.owner_user_id
		WHERE g.owner_user_id = ? AND g.org_id <> ''
	`, id); err != nil {
		return err
	}

	appRows, err := tx.Query(`SELECT id, client_id FROM client_apps WHERE owner_user_id = ? AND org_id = ''`, id)
	if err != nil {
		return err
	}
	appIDs := []string{}
	clientIDs := []string{}
	for appRows.Next() {
		var appID, clientID string
		if err := appRows.Scan(&appID, &clientID); err != nil {
			if closeErr := appRows.Close(); closeErr != nil {
				return closeErr
			}
			return err
		}
		appIDs = append(appIDs, appID)
		clientIDs = append(clientIDs, clientID)
	}
	if err := appRows.Err(); err != nil {
		_ = appRows.Close()
		return err
	}
	if err := appRows.Close(); err != nil {
		return err
	}

	if err := deleteAppsCascadeTx(tx, appIDs, clientIDs); err != nil {
		return err
	}

	statements := []struct {
		query string
		args  []any
	}{
		{query: `DELETE FROM sessions WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM refresh_tokens WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM auth_challenges WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM magic_link_challenges WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM passkeys WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_user_access_states WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM app_role_bindings WHERE subject_type = 'user' AND subject_id = ?`, args: []any{id}},
		{query: `DELETE FROM authorization_codes WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM consents WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM verification_codes WHERE channel = 'email' AND target = ?`, args: []any{email}},
		{query: `DELETE FROM verification_codes WHERE channel = 'sms' AND target = (SELECT phone FROM users WHERE id = ? LIMIT 1)`, args: []any{id}},
		{query: `DELETE FROM audit_logs WHERE category = 'user_operation' AND subject_user_id = ?`, args: []any{id}},
		{query: `UPDATE audit_logs SET subject_user_id = '', scope = 'platform' WHERE category = 'audit' AND subject_user_id = ?`, args: []any{id}},
		{query: `DELETE FROM user_risk_summaries WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE gm FROM org_group_members gm INNER JOIN org_groups g ON g.id = gm.group_id WHERE g.owner_user_id = ? AND g.org_id = ''`, args: []any{id}},
		{query: `DELETE b FROM app_group_bindings b INNER JOIN org_groups g ON g.id = b.group_id WHERE g.owner_user_id = ? AND g.org_id = ''`, args: []any{id}},
		{query: `DELETE arb FROM app_role_bindings arb INNER JOIN org_groups g ON g.id = arb.subject_id WHERE arb.subject_type = 'group' AND g.owner_user_id = ? AND g.org_id = ''`, args: []any{id}},
		{query: `DELETE FROM org_groups WHERE owner_user_id = ? AND org_id = ''`, args: []any{id}},
		{query: `DELETE FROM org_audit_logs WHERE owner_user_id = ? AND org_id = ''`, args: []any{id}},
		{query: `DELETE FROM org_resource_delegations WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM org_member_departments WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM org_group_members WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM org_members WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM org_invitations WHERE email = ?`, args: []any{email}},
		{query: `DELETE FROM role_bindings WHERE subject_type = 'user' AND subject_id = ?`, args: []any{id}},
		{query: `DELETE FROM user_notifications WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM device_profiles WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM login_history WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM user_password_histories WHERE user_id = ?`, args: []any{id}},
		{query: `DELETE FROM users WHERE id = ?`, args: []any{id}},
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt.query, stmt.args...); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *MySQLStore) ListOrgCreationApplications(statusFilter string) ([]domain.User, error) {
	normalized := strings.ToLower(strings.TrimSpace(statusFilter))
	var (
		rows *sql.Rows
		err  error
	)
	if normalized != "" && normalized != "all" {
		rows, err = s.db.Query(`
			SELECT `+userSelectColumns+`
			FROM users
			WHERE org_creation_status = ?
			ORDER BY updated_at DESC
		`, normalized)
	} else {
		rows, err = s.db.Query(`
			SELECT ` + userSelectColumns + `
			FROM users
			WHERE org_creation_status <> ''
			ORDER BY updated_at DESC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.User, 0)
	for rows.Next() {
		user, scanErr := scanUser(rows)
		if scanErr != nil || user.OrgCreationApplication == nil {
			continue
		}
		if normalized != "" && normalized != "all" && strings.ToLower(user.OrgCreationApplication.Status) != normalized {
			continue
		}
		items = append(items, user)
	}
	return items, nil
}

func (s *MySQLStore) ListUsersPendingDeletionLimited(before time.Time, limit int) ([]domain.User, error) {
	query := `
		SELECT ` + userSelectColumns + `
		FROM users
		WHERE deletion_scheduled_at IS NOT NULL AND deletion_scheduled_at <= ?
		ORDER BY deletion_scheduled_at ASC
	`
	args := []any{before}
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.User, 0)
	for rows.Next() {
		user, scanErr := scanUser(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, user)
	}
	return items, nil
}
