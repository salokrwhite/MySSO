package domain

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

type OrgEmailDomainStatus string

const (
	OrgEmailDomainPending  OrgEmailDomainStatus = "pending"
	OrgEmailDomainVerified OrgEmailDomainStatus = "verified"
)

type OrgEmailDomain struct {
	Domain            string               `json:"domain"`
	OrgID             string               `json:"org_id"`
	VerificationToken string               `json:"verification_token,omitempty"`
	Status            OrgEmailDomainStatus `json:"status"`
	DNSTXTHost        string               `json:"dns_txt_host"`
	DNSTXTValue       string               `json:"dns_txt_value,omitempty"`
	VerifiedAt        *time.Time           `json:"verified_at,omitempty"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`
}

func FormatOrgEmailDomainTXTHost(domainName string) string {
	d := strings.ToLower(strings.TrimSpace(domainName))
	if d == "" {
		return ""
	}
	return "_mysso-verify." + d
}

func FormatOrgEmailDomainTXTValue(token string) string {
	t := strings.TrimSpace(token)
	if t == "" {
		return ""
	}
	return "mysso-site-verification=" + t
}

var orgEmailDomainPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

var publicEmailDomainBlacklist = map[string]struct{}{
	"gmail.com":      {},
	"googlemail.com": {},
	"qq.com":         {},
	"foxmail.com":    {},
	"163.com":        {},
	"126.com":        {},
	"yeah.net":       {},
	"sina.com":       {},
	"sina.cn":        {},
	"sohu.com":       {},
	"aliyun.com":     {},
	"outlook.com":    {},
	"hotmail.com":    {},
	"live.com":       {},
	"msn.com":        {},
	"icloud.com":     {},
	"me.com":         {},
	"mac.com":        {},
	"yahoo.com":      {},
	"yahoo.co.jp":    {},
	"proton.me":      {},
	"protonmail.com": {},
	"139.com":        {},
	"189.cn":         {},
}

func ExtractEmailDomain(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	idx := strings.LastIndex(email, "@")
	if idx <= 0 || idx >= len(email)-1 {
		return ""
	}
	return strings.TrimSpace(email[idx+1:])
}

func DefaultBlockedOrgEmailDomains() []string {
	out := make([]string, 0, len(publicEmailDomainBlacklist))
	for d := range publicEmailDomainBlacklist {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

func IsPublicEmailDomain(domainName string) bool {
	_, blocked := publicEmailDomainBlacklist[strings.ToLower(strings.TrimSpace(domainName))]
	return blocked
}

func NormalizeEmailDomainList(raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		d := strings.ToLower(strings.TrimSpace(item))
		d = strings.TrimPrefix(d, "@")
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if !orgEmailDomainPattern.MatchString(d) {
			return nil, fmt.Errorf("invalid email root domain: %s", d)
		}
		if _, exists := seen[d]; exists {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	return out, nil
}

func NormalizeAndValidateOrgEmailDomainsWithBlacklist(raw []string, blocked []string) ([]string, error) {
	normalized, err := NormalizeEmailDomainList(raw)
	if err != nil {
		return nil, err
	}
	blockedSet := publicEmailDomainBlacklist
	if blocked != nil {
		blockedSet = make(map[string]struct{}, len(blocked))
		for _, item := range blocked {
			d := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item), "@")))
			if d != "" {
				blockedSet[d] = struct{}{}
			}
		}
	}
	for _, d := range normalized {
		if _, isBlocked := blockedSet[d]; isBlocked {
			return nil, fmt.Errorf("public email domain cannot be bound to an organization: %s", d)
		}
	}
	return normalized, nil
}

func NormalizeAndValidateOrgEmailDomains(raw []string) ([]string, error) {
	return NormalizeAndValidateOrgEmailDomainsWithBlacklist(raw, nil)
}
