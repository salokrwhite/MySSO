package org

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"

	"mysso/backend/internal/service/common/orgdomain"
	"mysso/backend/internal/service/common/passwordpolicy"
	"mysso/backend/internal/service/rbac"
	"mysso/backend/internal/store"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$`)

type LookupTXTFunc func(ctx context.Context, host string) ([]string, error)

type SettingsProvider interface {
	GetPasswordPolicy() passwordpolicy.Policy
	GetOrgBlockedEmailDomains() []string
}

type Service struct {
	store     store.Store
	rbac      *rbac.Service
	settings  SettingsProvider
	lookupTXT LookupTXTFunc
}

func NewService(st store.Store, rbacSvc *rbac.Service) *Service {
	return &Service{
		store: st,
		rbac:  rbacSvc,
	}
}

func (s *Service) SetSettingsProvider(provider SettingsProvider) {
	s.settings = provider
}

func (s *Service) getPasswordPolicy() passwordpolicy.Policy {
	if s.settings != nil {
		return s.settings.GetPasswordPolicy()
	}
	return passwordpolicy.LoadFromStore(s.store)
}

func (s *Service) getBlockedEmailDomains() []string {
	if s.settings != nil {
		return s.settings.GetOrgBlockedEmailDomains()
	}
	return orgdomain.LoadBlockedEmailDomains(s.store)
}

func (s *Service) SetLookupTXTFunc(fn LookupTXTFunc) {
	s.lookupTXT = fn
}

func generateSecureToken(bytes int) string {
	buf := make([]byte, bytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func sanitizeSlug(raw, fallbackName string) string {
	candidate := strings.ToLower(strings.TrimSpace(raw))
	if candidate == "" {
		candidate = strings.ToLower(strings.TrimSpace(fallbackName))
	}
	var b strings.Builder
	prevDash := false
	for _, r := range candidate {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteRune('-')
			prevDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) < 3 {
		slug = "org-" + generateSecureToken(4)
	}
	if len(slug) > 64 {
		slug = strings.TrimRight(slug[:64], "-")
	}
	return slug
}
