package org

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/orgdomain"
)

const (
	PendingOrgEmailDomainClaimTTL = 72 * time.Hour
	dnsTXTVerifyTimeout           = 5 * time.Second
	dnsTXTPerResolverTimeout      = 2 * time.Second
)

// Priority order: AliDNS -> Tencent DNSPod -> Cloudflare -> Google (followed by system default).
var publicDNSTXTResolvers = []string{
	"223.5.5.5:53",
	"223.6.6.6:53",
	"119.29.29.29:53",
	"1.1.1.1:53",
	"8.8.8.8:53",
}

func txtRecordsContainValue(records []string, expectedValue string) bool {
	for _, txt := range records {
		cleaned := strings.Trim(strings.TrimSpace(txt), "\"")
		if cleaned == expectedValue {
			return true
		}
	}
	return false
}

func lookupTXTFromServer(parentCtx context.Context, serverAddr, host string) ([]string, error) {
	rCtx, cancel := context.WithTimeout(parentCtx, dnsTXTPerResolverTimeout)
	defer cancel()
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			dialer := net.Dialer{Timeout: dnsTXTPerResolverTimeout}
			return dialer.DialContext(ctx, network, serverAddr)
		},
	}
	return resolver.LookupTXT(rCtx, host)
}

func isForbiddenPrivateDomainSuffix(domainName string) bool {
	d := strings.ToLower(strings.TrimSpace(domainName))
	for _, suffix := range []string{".local", ".internal", ".localhost", ".arpa", ".lan", ".home", ".corp", ".intranet"} {
		if d == strings.TrimPrefix(suffix, ".") || strings.HasSuffix(d, suffix) {
			return true
		}
	}
	return false
}

func lookupTXTWithPublicResolvers(ctx context.Context, host, expectedValue string) (bool, bool, error) {
	var sawAnyRecord bool
	var lastErr error

	if ctx.Err() != nil || len(publicDNSTXTResolvers) == 0 {
		return false, sawAnyRecord, lastErr
	}

	// 2. Concurrent fallback across public resolvers; cancel immediately on first match.
	type resolverResult struct {
		matched bool
		sawAny  bool
		err     error
	}
	qCtx, qCancel := context.WithCancel(ctx)
	defer qCancel()

	resCh := make(chan resolverResult, len(publicDNSTXTResolvers))
	for _, addr := range publicDNSTXTResolvers {
		serverAddr := addr
		go func() {
			records, err := lookupTXTFromServer(qCtx, serverAddr, host)
			if err != nil {
				resCh <- resolverResult{err: err}
				return
			}
			if len(records) > 0 {
				resCh <- resolverResult{
					matched: txtRecordsContainValue(records, expectedValue),
					sawAny:  true,
				}
				return
			}
			resCh <- resolverResult{}
		}()
	}

	for range publicDNSTXTResolvers {
		select {
		case r := <-resCh:
			if r.sawAny {
				sawAnyRecord = true
			}
			if r.matched {
				qCancel()
				return true, true, nil
			}
			if r.err != nil {
				lastErr = r.err
			}
		case <-ctx.Done():
			if lastErr == nil {
				lastErr = ctx.Err()
			}
			return false, sawAnyRecord, lastErr
		}
	}

	return false, sawAnyRecord, lastErr
}

func decorateOrgEmailDomain(rec domain.OrgEmailDomain) domain.OrgEmailDomain {
	rec.DNSTXTHost = domain.FormatOrgEmailDomainTXTHost(rec.Domain)
	rec.DNSTXTValue = domain.FormatOrgEmailDomainTXTValue(rec.VerificationToken)
	return rec
}

func (s *Service) ListOrgEmailDomains(orgID string) ([]domain.OrgEmailDomain, error) {
	items, err := s.store.ListOrgEmailDomains(strings.TrimSpace(orgID))
	if err != nil {
		return nil, err
	}
	out := make([]domain.OrgEmailDomain, 0, len(items))
	for _, item := range items {
		out = append(out, decorateOrgEmailDomain(item))
	}
	return out, nil
}

func (s *Service) ListAllOrgEmailDomainsGrouped() (map[string][]domain.OrgEmailDomain, error) {
	items, err := s.store.ListAllOrgEmailDomains()
	if err != nil {
		return nil, err
	}
	grouped := make(map[string][]domain.OrgEmailDomain)
	for _, item := range items {
		grouped[item.OrgID] = append(grouped[item.OrgID], decorateOrgEmailDomain(item))
	}
	return grouped, nil
}

func (s *Service) listVerifiedDomainNames(orgID string) ([]string, error) {
	items, err := s.store.ListOrgEmailDomains(strings.TrimSpace(orgID))
	if err != nil {
		return nil, err
	}
	verified := make([]string, 0, len(items))
	for _, item := range items {
		if item.Status == domain.OrgEmailDomainVerified {
			verified = append(verified, item.Domain)
		}
	}
	return verified, nil
}

func (s *Service) syncOrgVerifiedEmailDomainsToSettings(orgID string) (domain.Organization, error) {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	verified, err := s.listVerifiedDomainNames(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	orgItem.Settings.AllowedEmailDomains = verified
	if len(verified) == 0 {
		orgItem.Settings.RestrictEmailDomainPlatformRegister = false
	}
	orgItem.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateOrganization(orgItem); err != nil {
		return domain.Organization{}, err
	}
	return orgItem, nil
}

func (s *Service) AddOrgEmailDomain(orgID, rawDomain string) (domain.OrgEmailDomain, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgEmailDomain{}, err
	}
	if _, err := s.store.GetOrganization(orgID); err != nil {
		return domain.OrgEmailDomain{}, err
	}
	normalizedList, err := domain.NormalizeAndValidateOrgEmailDomainsWithBlacklist(
		[]string{rawDomain},
		orgdomain.LoadBlockedEmailDomains(s.store),
	)
	if err != nil {
		return domain.OrgEmailDomain{}, err
	}
	if len(normalizedList) == 0 {
		return domain.OrgEmailDomain{}, fmt.Errorf("valid email root domain is required")
	}
	domainName := normalizedList[0]
	now := time.Now().UTC()

	if existing, getErr := s.store.GetOrgEmailDomainByOrg(orgID, domainName); getErr == nil && existing.OrgID == orgID {
		return domain.OrgEmailDomain{}, fmt.Errorf("email domain %s is already added to this organization", domainName)
	}
	if existing, getErr := s.store.GetOrgEmailDomain(domainName); getErr == nil && existing.Status == domain.OrgEmailDomainVerified {
		if existing.OrgID == orgID {
			return domain.OrgEmailDomain{}, fmt.Errorf("email domain %s is already added to this organization", domainName)
		}
		return domain.OrgEmailDomain{}, fmt.Errorf("email domain %s is already verified and bound to another organization", domainName)
	}

	token := generateSecureToken(24)
	rec := domain.OrgEmailDomain{
		Domain:            domainName,
		OrgID:             orgID,
		VerificationToken: token,
		Status:            domain.OrgEmailDomainPending,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.store.CreateOrgEmailDomain(rec); err != nil {
		return domain.OrgEmailDomain{}, err
	}
	return decorateOrgEmailDomain(rec), nil
}

func (s *Service) VerifyOrgEmailDomain(orgID, rawDomain string) (domain.OrgEmailDomain, domain.Organization, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return domain.OrgEmailDomain{}, domain.Organization{}, err
	}
	normalizedList, err := domain.NormalizeEmailDomainList([]string{rawDomain})
	if err != nil || len(normalizedList) == 0 {
		return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("valid email root domain is required")
	}
	domainName := normalizedList[0]

	rec, err := s.store.GetOrgEmailDomainByOrg(orgID, domainName)
	if err != nil || rec.OrgID != orgID {
		return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("email domain %s is not registered for this organization", domainName)
	}
	if rec.Status == domain.OrgEmailDomainVerified {
		updatedOrg, syncErr := s.syncOrgVerifiedEmailDomainsToSettings(orgID)
		if syncErr != nil {
			return domain.OrgEmailDomain{}, domain.Organization{}, syncErr
		}
		return decorateOrgEmailDomain(rec), updatedOrg, nil
	}

	if isForbiddenPrivateDomainSuffix(rec.Domain) {
		return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("private or internal email domains cannot be verified")
	}

	host := domain.FormatOrgEmailDomainTXTHost(rec.Domain)
	expectedValue := domain.FormatOrgEmailDomainTXTValue(rec.VerificationToken)
	ctx, cancel := context.WithTimeout(context.Background(), dnsTXTVerifyTimeout)
	defer cancel()

	matched := false
	if s.lookupTXT != nil {
		txtRecords, lookupErr := s.lookupTXT(ctx, host)
		if lookupErr != nil {
			return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("DNS TXT lookup failed for %s; please verify the TXT record has propagated", host)
		}
		matched = txtRecordsContainValue(txtRecords, expectedValue)
	} else {
		var sawAnyRecord bool
		var lastErr error
		matched, sawAnyRecord, lastErr = lookupTXTWithPublicResolvers(ctx, host, expectedValue)
		if !matched && !sawAnyRecord && lastErr != nil {
			return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("DNS TXT lookup failed for %s; please verify the TXT record has propagated to public DNS", host)
		}
	}
	if !matched {
		return domain.OrgEmailDomain{}, domain.Organization{}, fmt.Errorf("DNS TXT record mismatch on %s: expected %s", host, expectedValue)
	}

	now := time.Now().UTC()
	if err := s.store.MarkOrgEmailDomainVerified(orgID, rec.Domain, now); err != nil {
		return domain.OrgEmailDomain{}, domain.Organization{}, err
	}
	rec.Status = domain.OrgEmailDomainVerified
	rec.VerifiedAt = &now
	rec.UpdatedAt = now

	// Mark existing managed members of this org on the newly verified domain as email_verified in one batch update.
	_ = s.store.MarkManagedOrgUsersEmailVerifiedByDomains(orgID, []string{rec.Domain})

	updatedOrg, err := s.syncOrgVerifiedEmailDomainsToSettings(orgID)
	if err != nil {
		return domain.OrgEmailDomain{}, domain.Organization{}, err
	}
	return decorateOrgEmailDomain(rec), updatedOrg, nil
}

func (s *Service) DeleteOrgEmailDomain(orgID, rawDomain string) (domain.Organization, error) {
	normalizedList, err := domain.NormalizeEmailDomainList([]string{rawDomain})
	if err != nil || len(normalizedList) == 0 {
		return domain.Organization{}, fmt.Errorf("valid email root domain is required")
	}
	domainName := normalizedList[0]
	if err := s.store.DeleteOrgEmailDomain(orgID, domainName); err != nil {
		return domain.Organization{}, fmt.Errorf("domain not bound to this organization")
	}
	return s.syncOrgVerifiedEmailDomainsToSettings(orgID)
}

func (s *Service) AdminReplaceOrgEmailDomains(orgID string, rawDomains []string, restrictRegister bool) (domain.Organization, error) {
	orgItem, err := s.store.GetOrganization(orgID)
	if err != nil {
		return domain.Organization{}, err
	}
	normalizedDomains, err := domain.NormalizeAndValidateOrgEmailDomainsWithBlacklist(
		rawDomains,
		orgdomain.LoadBlockedEmailDomains(s.store),
	)
	if err != nil {
		return domain.Organization{}, err
	}
	now := time.Now().UTC()
	if err := s.store.ReplaceOrgVerifiedEmailDomains(orgID, normalizedDomains, now); err != nil {
		return domain.Organization{}, err
	}
	orgItem.Settings.AllowedEmailDomains = normalizedDomains
	if len(normalizedDomains) == 0 {
		orgItem.Settings.RestrictEmailDomainPlatformRegister = false
	} else {
		orgItem.Settings.RestrictEmailDomainPlatformRegister = restrictRegister
	}
	orgItem.UpdatedAt = now
	if err := s.store.UpdateOrganization(orgItem); err != nil {
		return domain.Organization{}, err
	}
	if len(normalizedDomains) > 0 {
		_ = s.store.MarkManagedOrgUsersEmailVerifiedByDomains(orgID, normalizedDomains)
	}
	return orgItem, nil
}
