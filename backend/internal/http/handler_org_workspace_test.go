package http

import (
	"encoding/json"
	"testing"

	"mysso/backend/internal/domain"
)

func TestMergeOrgSettingsPatchPreservesAndUpdatesLoginPolicyFields(t *testing.T) {
	base := domain.OrgSettings{
		RequireMFA:              false,
		EnablePasswordLogin:     true,
		EnableMagicLinkLogin:    true,
		EnablePasskeyLogin:      true,
		LoginIPAllowlist:        "10.0.0.0/8",
		LoginTimeWindowEnabled:  true,
		LoginTimeWindowStart:    "09:00",
		LoginTimeWindowEnd:      "18:00",
		LoginTimeWindowDays:     "1,2,3,4,5",
		LoginTimeWindowTimezone: "Asia/Shanghai",
	}

	// Partial patch omitting login policy fields must preserve existing values.
	var partial orgSettingsPatchRequest
	if err := json.Unmarshal([]byte(`{"require_mfa": true}`), &partial); err != nil {
		t.Fatalf("unmarshal partial patch: %v", err)
	}
	merged := mergeOrgSettingsPatch(base, &partial)
	if merged == nil {
		t.Fatalf("expected non-nil merged settings")
	}
	if !merged.RequireMFA {
		t.Fatalf("expected RequireMFA=true")
	}
	if merged.LoginIPAllowlist != "10.0.0.0/8" || !merged.LoginTimeWindowEnabled ||
		merged.LoginTimeWindowStart != "09:00" || merged.LoginTimeWindowEnd != "18:00" ||
		merged.LoginTimeWindowDays != "1,2,3,4,5" || merged.LoginTimeWindowTimezone != "Asia/Shanghai" {
		t.Fatalf("partial patch unexpectedly altered login policy fields: %+v", *merged)
	}

	// Explicit update of all login policy fields (including overnight window) must be applied.
	payload := `{
		"login_ip_allowlist": "192.168.1.0/24\n203.0.113.10",
		"login_time_window_enabled": true,
		"login_time_window_start": "22:00",
		"login_time_window_end": "06:00",
		"login_time_window_days": "1,2,3,4,5,6,7",
		"login_time_window_timezone": "UTC"
	}`
	var full orgSettingsPatchRequest
	if err := json.Unmarshal([]byte(payload), &full); err != nil {
		t.Fatalf("unmarshal full patch: %v", err)
	}
	merged = mergeOrgSettingsPatch(base, &full)
	if merged.LoginIPAllowlist != "192.168.1.0/24\n203.0.113.10" {
		t.Fatalf("unexpected LoginIPAllowlist: %q", merged.LoginIPAllowlist)
	}
	if !merged.LoginTimeWindowEnabled || merged.LoginTimeWindowStart != "22:00" ||
		merged.LoginTimeWindowEnd != "06:00" || merged.LoginTimeWindowDays != "1,2,3,4,5,6,7" ||
		merged.LoginTimeWindowTimezone != "UTC" {
		t.Fatalf("unexpected time window settings: %+v", *merged)
	}

	// Explicit empty string clears LoginIPAllowlist and false disables window.
	var clearPatch orgSettingsPatchRequest
	if err := json.Unmarshal([]byte(`{"login_ip_allowlist": "", "login_time_window_enabled": false}`), &clearPatch); err != nil {
		t.Fatalf("unmarshal clear patch: %v", err)
	}
	merged = mergeOrgSettingsPatch(*merged, &clearPatch)
	if merged.LoginIPAllowlist != "" || merged.LoginTimeWindowEnabled {
		t.Fatalf("expected cleared allowlist and disabled window, got: %+v", *merged)
	}
}
