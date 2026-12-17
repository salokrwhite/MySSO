package risk

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/store/memory"
)

func TestIPNormalizationInBlacklistAndTrustedIP(t *testing.T) {
	mem := memory.NewStore()
	svc := New(&deps.Deps{Store: mem, Cfg: &config.Config{}})
	now := time.Now().UTC()

	if err := svc.AddIPBlacklist(domain.IPBlacklistEntry{
		ID:        "bl_v6",
		IPAddress: "2001:db8::1",
		Reason:    "test ipv6",
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("AddIPBlacklist: %v", err)
	}

	// Non-canonical expanded IPv6 and [IPv6]:port must match canonical 2001:db8::1
	for _, probe := range []string{"2001:0db8:0:0:0:0:0:1", "[2001:db8::1]:443"} {
		if _, hit, err := svc.IsIPBlacklisted(probe, now); err != nil || !hit {
			t.Fatalf("expected IsIPBlacklisted(%q) to hit 2001:db8::1, got hit=%v err=%v", probe, hit, err)
		}
	}

	if !trustedIP("2001:0db8:0:0:0:0:0:1", []string{"2001:db8::1"}) {
		t.Fatalf("expected trustedIP to match non-canonical IPv6 representations")
	}
	if !trustedIP("10.1.2.3:8080", []string{"10.1.2.3"}) {
		t.Fatalf("expected trustedIP to strip host:port")
	}

	parsedList := parseJSONList(`[" 10.0.0.1 ", "", "  ", "192.168.1.0/24 "]`)
	if len(parsedList) != 2 || parsedList[0] != "10.0.0.1" || parsedList[1] != "192.168.1.0/24" {
		t.Fatalf("expected trimmed non-empty JSON list, got %#v", parsedList)
	}
}
