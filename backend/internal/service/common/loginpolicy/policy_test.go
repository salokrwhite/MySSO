package loginpolicy

import (
	"testing"
	"time"
)

func TestValidateAndCheckIPAllowlist(t *testing.T) {
	p, err := ValidateAndNormalize(Policy{
		IPAllowlist: "10.0.0.1, 192.168.1.0/24\n2001:db8::/32",
	})
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if err := Check(p, "10.0.0.1", time.Now().UTC()); err != nil {
		t.Fatalf("expected exact IP to be allowed: %v", err)
	}
	if err := Check(p, "192.168.1.42", time.Now().UTC()); err != nil {
		t.Fatalf("expected CIDR IP to be allowed: %v", err)
	}
	if err := Check(p, "192.168.2.1", time.Now().UTC()); err == nil {
		t.Fatalf("expected non-matching IP to be rejected")
	}
	if _, err := ValidateAndNormalize(Policy{IPAllowlist: "not-an-ip"}); err == nil {
		t.Fatalf("expected invalid IP to fail validation")
	}
}

func TestValidateAndCheckTimeWindow(t *testing.T) {
	p, err := ValidateAndNormalize(Policy{
		TimeWindowEnabled:  true,
		TimeWindowStart:    "09:00",
		TimeWindowEnd:      "18:00",
		TimeWindowDays:     "1,2,3,4,5",
		TimeWindowTimezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	loc := time.FixedZone("Asia/Shanghai", 8*3600)
	// Wednesday 10:30 -> allowed
	wed1030 := time.Date(2026, 12, 16, 10, 30, 0, 0, loc)
	if err := Check(p, "1.2.3.4", wed1030); err != nil {
		t.Fatalf("expected Wed 10:30 to be allowed: %v", err)
	}
	// Wednesday 20:00 -> blocked
	wed2000 := time.Date(2026, 12, 16, 20, 0, 0, 0, loc)
	if err := Check(p, "1.2.3.4", wed2000); err == nil {
		t.Fatalf("expected Wed 20:00 to be blocked")
	}
	// Saturday 10:30 -> blocked
	sat1030 := time.Date(2026, 12, 19, 10, 30, 0, 0, loc)
	if err := Check(p, "1.2.3.4", sat1030); err == nil {
		t.Fatalf("expected Sat 10:30 to be blocked")
	}

	// Overnight window: Mon-Fri 22:00-06:00
	overnight, err := ValidateAndNormalize(Policy{
		TimeWindowEnabled:  true,
		TimeWindowStart:    "22:00",
		TimeWindowEnd:      "06:00",
		TimeWindowDays:     "1,2,3,4,5",
		TimeWindowTimezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("overnight validation: %v", err)
	}
	// Monday 02:00 (Sunday night shift, Sun=7 not allowed) -> MUST be blocked
	mon0200 := time.Date(2026, 12, 14, 2, 0, 0, 0, loc)
	if err := Check(overnight, "1.2.3.4", mon0200); err == nil {
		t.Fatalf("expected Mon 02:00 to be blocked for Mon-Fri 22:00-06:00 overnight shift")
	}
	// Saturday 02:00 (Friday night shift, Fri=5 allowed) -> MUST be allowed
	sat0200 := time.Date(2026, 12, 19, 2, 0, 0, 0, loc)
	if err := Check(overnight, "1.2.3.4", sat0200); err != nil {
		t.Fatalf("expected Sat 02:00 to be allowed for Mon-Fri 22:00-06:00 overnight shift: %v", err)
	}
}
