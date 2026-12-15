package mysql

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func scanOrgEmailDomain(scanner interface{ Scan(dest ...any) error }) (domain.OrgEmailDomain, error) {
	var item domain.OrgEmailDomain
	var verifiedAt sql.NullTime
	if err := scanner.Scan(&item.Domain, &item.OrgID, &item.VerificationToken, &item.Status, &verifiedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.OrgEmailDomain{}, ErrNotFound
		}
		return domain.OrgEmailDomain{}, err
	}
	if verifiedAt.Valid {
		t := verifiedAt.Time
		item.VerifiedAt = &t
	}
	item.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(item.Domain)
	item.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(item.VerificationToken)
	return item, nil
}

func (s *MySQLStore) ListOrgEmailDomains(orgID string) ([]domain.OrgEmailDomain, error) {
	rows, err := s.db.Query(`
		SELECT domain, org_id, verification_token, status, verified_at, created_at, updated_at
		FROM org_email_domains
		WHERE org_id = ?
		ORDER BY created_at ASC, domain ASC
	`, strings.TrimSpace(orgID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgEmailDomain{}
	for rows.Next() {
		item, scanErr := scanOrgEmailDomain(rows)
		if scanErr == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) ListAllOrgEmailDomains() ([]domain.OrgEmailDomain, error) {
	rows, err := s.db.Query(`
		SELECT domain, org_id, verification_token, status, verified_at, created_at, updated_at
		FROM org_email_domains
		ORDER BY created_at ASC, domain ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.OrgEmailDomain{}
	for rows.Next() {
		item, scanErr := scanOrgEmailDomain(rows)
		if scanErr == nil {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *MySQLStore) GetOrgEmailDomain(domainName string) (domain.OrgEmailDomain, error) {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	return scanOrgEmailDomain(s.db.QueryRow(`
		SELECT domain, org_id, verification_token, status, verified_at, created_at, updated_at
		FROM org_email_domains
		WHERE domain = ?
		ORDER BY CASE WHEN status = 'verified' THEN 0 ELSE 1 END, created_at ASC
		LIMIT 1
	`, normalized))
}

func (s *MySQLStore) GetOrgEmailDomainByOrg(orgID, domainName string) (domain.OrgEmailDomain, error) {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	return scanOrgEmailDomain(s.db.QueryRow(`
		SELECT domain, org_id, verification_token, status, verified_at, created_at, updated_at
		FROM org_email_domains
		WHERE org_id = ? AND domain = ?
	`, strings.TrimSpace(orgID), normalized))
}

func (s *MySQLStore) CreateOrgEmailDomain(item domain.OrgEmailDomain) error {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item.Domain), "@")))
	if normalized == "" {
		return fmt.Errorf("domain is required")
	}
	orgID := strings.TrimSpace(item.OrgID)
	status := item.Status
	if status == "" {
		status = domain.OrgEmailDomainPending
	}
	now := item.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	updatedAt := item.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = now
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Reject if ANY organization has already verified this domain.
	var verifiedOrgID string
	vErr := tx.QueryRow(`
		SELECT org_id FROM org_email_domains WHERE domain = ? AND status = 'verified' FOR UPDATE
	`, normalized).Scan(&verifiedOrgID)
	if vErr == nil {
		if verifiedOrgID == orgID {
			return fmt.Errorf("email domain %s is already added to this organization", normalized)
		}
		return fmt.Errorf("email domain %s is already bound to another organization", normalized)
	} else if vErr != sql.ErrNoRows {
		return vErr
	}

	// Reject if THIS organization already added this domain.
	var selfStatus string
	sErr := tx.QueryRow(`
		SELECT status FROM org_email_domains WHERE org_id = ? AND domain = ? FOR UPDATE
	`, orgID, normalized).Scan(&selfStatus)
	if sErr == nil {
		return fmt.Errorf("email domain %s is already added to this organization", normalized)
	} else if sErr != sql.ErrNoRows {
		return sErr
	}

	var verifiedDomain sql.NullString
	if status == domain.OrgEmailDomainVerified {
		verifiedDomain = sql.NullString{String: normalized, Valid: true}
	}

	if _, err := tx.Exec(`
		INSERT INTO org_email_domains (domain, org_id, verification_token, status, verified_domain, verified_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, normalized, orgID, strings.TrimSpace(item.VerificationToken), status, verifiedDomain, nullableTime(item.VerifiedAt), now, updatedAt); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("email domain %s is already bound to another organization", normalized)
		}
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) MarkOrgEmailDomainVerified(orgID, domainName string, verifiedAt time.Time) error {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	orgID = strings.TrimSpace(orgID)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		UPDATE org_email_domains
		SET status = 'verified', verified_domain = domain, verified_at = ?, updated_at = ?
		WHERE org_id = ? AND domain = ?
	`, verifiedAt, verifiedAt, orgID, normalized)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return fmt.Errorf("email domain %s is already bound to another organization", normalized)
		}
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	// Clean up unverified pending claims by other organizations for the now-verified domain.
	if _, err := tx.Exec(`
		DELETE FROM org_email_domains WHERE domain = ? AND org_id <> ? AND status <> 'verified'
	`, normalized, orgID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) DeleteOrgEmailDomain(orgID, domainName string) error {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	res, err := s.db.Exec(`
		DELETE FROM org_email_domains WHERE org_id = ? AND domain = ?
	`, strings.TrimSpace(orgID), normalized)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MySQLStore) ReplaceOrgVerifiedEmailDomains(orgID string, domains []string, now time.Time) error {
	orgID = strings.TrimSpace(orgID)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	normalized := make([]string, 0, len(domains))
	seen := map[string]struct{}{}
	for _, raw := range domains {
		d := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "@")))
		if d == "" {
			continue
		}
		if _, dup := seen[d]; dup {
			continue
		}
		seen[d] = struct{}{}
		normalized = append(normalized, d)

		var ownerOrgID string
		qErr := tx.QueryRow(`SELECT org_id FROM org_email_domains WHERE domain = ? AND status = 'verified' FOR UPDATE`, d).Scan(&ownerOrgID)
		if qErr == nil && ownerOrgID != orgID {
			return fmt.Errorf("email domain %s is already bound to another organization", d)
		} else if qErr != nil && qErr != sql.ErrNoRows {
			return qErr
		}
	}

	if _, err := tx.Exec(`DELETE FROM org_email_domains WHERE org_id = ?`, orgID); err != nil {
		return err
	}
	for _, d := range normalized {
		if _, err := tx.Exec(`DELETE FROM org_email_domains WHERE domain = ? AND org_id <> ? AND status <> 'verified'`, d, orgID); err != nil {
			return err
		}
		tok := strings.ReplaceAll(uuid.NewString(), "-", "") + strings.ReplaceAll(uuid.NewString(), "-", "")
		if _, err := tx.Exec(`
			INSERT INTO org_email_domains (domain, org_id, verification_token, status, verified_domain, verified_at, created_at, updated_at)
			VALUES (?, ?, ?, 'verified', ?, ?, ?, ?)
		`, d, orgID, tok, d, now, now, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *MySQLStore) FindActiveOrgByVerifiedEmailDomain(domainName string) (domain.Organization, error) {
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(domainName), "@")))
	if normalized == "" {
		return domain.Organization{}, ErrNotFound
	}
	return scanOrganization(s.db.QueryRow(`
		SELECT o.id, o.slug, o.name, o.logo_url, o.description, o.org_type, o.status, o.owner_user_id, o.settings_json, o.deletion_requested_at, o.deletion_scheduled_at, o.created_at, o.updated_at
		FROM org_email_domains d
		INNER JOIN organizations o ON o.id = d.org_id
		WHERE d.domain = ? AND d.status = 'verified' AND o.status = 'active'
		LIMIT 1
	`, normalized))
}
