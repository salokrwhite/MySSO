package loginpolicy

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultTimeWindowStart    = "09:00"
	DefaultTimeWindowEnd      = "18:00"
	DefaultTimeWindowDays     = "1,2,3,4,5"
	DefaultTimeWindowTimezone = "Asia/Shanghai"
)

type Policy struct {
	IPAllowlist        string
	TimeWindowEnabled  bool
	TimeWindowStart    string
	TimeWindowEnd      string
	TimeWindowDays     string
	TimeWindowTimezone string
}

func SplitIPList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	})
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func ValidateAndNormalize(p Policy) (Policy, error) {
	entries := SplitIPList(p.IPAllowlist)
	for _, entry := range entries {
		if strings.Contains(entry, "/") {
			if _, _, err := net.ParseCIDR(entry); err != nil {
				return Policy{}, fmt.Errorf("invalid IP/CIDR entry in allowlist: %s", entry)
			}
		} else {
			if net.ParseIP(entry) == nil {
				return Policy{}, fmt.Errorf("invalid IP address in allowlist: %s", entry)
			}
		}
	}
	p.IPAllowlist = strings.Join(entries, "\n")

	p.TimeWindowStart = strings.TrimSpace(p.TimeWindowStart)
	if p.TimeWindowStart == "" {
		p.TimeWindowStart = DefaultTimeWindowStart
	}
	p.TimeWindowEnd = strings.TrimSpace(p.TimeWindowEnd)
	if p.TimeWindowEnd == "" {
		p.TimeWindowEnd = DefaultTimeWindowEnd
	}
	p.TimeWindowDays = strings.TrimSpace(p.TimeWindowDays)
	if p.TimeWindowDays == "" {
		p.TimeWindowDays = DefaultTimeWindowDays
	}
	p.TimeWindowTimezone = strings.TrimSpace(p.TimeWindowTimezone)
	if p.TimeWindowTimezone == "" {
		p.TimeWindowTimezone = DefaultTimeWindowTimezone
	}

	if p.TimeWindowEnabled {
		startMin, err := parseHHMM(p.TimeWindowStart)
		if err != nil {
			return Policy{}, fmt.Errorf("invalid login time window start: %w", err)
		}
		endMin, err := parseHHMM(p.TimeWindowEnd)
		if err != nil {
			return Policy{}, fmt.Errorf("invalid login time window end: %w", err)
		}
		if startMin == endMin {
			return Policy{}, fmt.Errorf("login time window start and end cannot be identical")
		}
		days, err := parseWeekdays(p.TimeWindowDays)
		if err != nil {
			return Policy{}, err
		}
		p.TimeWindowDays = formatWeekdays(days)
		if _, err := loadLocationWithFallback(p.TimeWindowTimezone); err != nil {
			return Policy{}, fmt.Errorf("invalid login time window timezone: %s", p.TimeWindowTimezone)
		}
	}
	return p, nil
}

func Check(p Policy, ip string, now time.Time) error {
	entries := SplitIPList(p.IPAllowlist)
	if len(entries) > 0 {
		if !ipMatchesEntries(ip, entries) {
			return fmt.Errorf("login is not allowed from this IP address")
		}
	}
	if p.TimeWindowEnabled {
		if !timeMatchesWindow(p, now) {
			return fmt.Errorf("login is not allowed outside the configured time window")
		}
	}
	return nil
}

func ipMatchesEntries(rawIP string, entries []string) bool {
	trimmed := strings.TrimSpace(rawIP)
	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = host
	}
	parsed := net.ParseIP(trimmed)
	if parsed == nil {
		return false
	}
	for _, entry := range entries {
		if strings.Contains(entry, "/") {
			if _, network, err := net.ParseCIDR(entry); err == nil && network.Contains(parsed) {
				return true
			}
		} else {
			if target := net.ParseIP(entry); target != nil && target.Equal(parsed) {
				return true
			}
		}
	}
	return false
}

func timeMatchesWindow(p Policy, now time.Time) bool {
	loc, err := loadLocationWithFallback(p.TimeWindowTimezone)
	if err != nil {
		return false
	}
	local := now.In(loc)
	days, err := parseWeekdays(p.TimeWindowDays)
	if err != nil || len(days) == 0 {
		return false
	}
	startMin, err1 := parseHHMM(p.TimeWindowStart)
	endMin, err2 := parseHHMM(p.TimeWindowEnd)
	if err1 != nil || err2 != nil {
		return false
	}
	dayAllowed := func(iso int) bool {
		for _, d := range days {
			if d == iso {
				return true
			}
		}
		return false
	}
	// Go time.Weekday: Sunday=0, Monday=1..Saturday=6 -> ISO weekday 1=Mon..7=Sun
	isoDay := int(local.Weekday())
	if isoDay == 0 {
		isoDay = 7
	}
	curMin := local.Hour()*60 + local.Minute()
	if startMin < endMin {
		return dayAllowed(isoDay) && curMin >= startMin && curMin <= endMin
	}
	// Overnight window (e.g. 22:00 - 06:00):
	// Evening portion (>= startMin) belongs to today's weekday;
	// Early-morning portion (<= endMin) belongs to yesterday's weekday.
	prevIsoDay := ((isoDay + 5) % 7) + 1
	return (dayAllowed(isoDay) && curMin >= startMin) || (dayAllowed(prevIsoDay) && curMin <= endMin)
}

func parseHHMM(raw string) (int, error) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("expected HH:MM format")
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("invalid HH:MM value")
	}
	return h*60 + m, nil
}

func parseWeekdays(raw string) ([]int, error) {
	parts := strings.Split(strings.TrimSpace(raw), ",")
	seen := map[int]bool{}
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		d, err := strconv.Atoi(trimmed)
		if err != nil || d < 1 || d > 7 {
			return nil, fmt.Errorf("invalid weekday value: %s (expected 1-7)", trimmed)
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("at least one weekday must be selected for login time window")
	}
	return out, nil
}

func formatWeekdays(days []int) string {
	parts := make([]string, 0, len(days))
	for _, d := range days {
		parts = append(parts, strconv.Itoa(d))
	}
	return strings.Join(parts, ",")
}

func loadLocationWithFallback(tz string) (*time.Location, error) {
	tz = strings.TrimSpace(tz)
	if tz == "" || strings.EqualFold(tz, "UTC") {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(tz)
	if err == nil {
		return loc, nil
	}
	// Fallback for environments without system tzdata
	switch tz {
	case "Asia/Shanghai", "Asia/Hong_Kong", "Asia/Taipei", "Asia/Singapore":
		return time.FixedZone(tz, 8*3600), nil
	case "Asia/Tokyo", "Asia/Seoul":
		return time.FixedZone(tz, 9*3600), nil
	case "America/New_York":
		return time.FixedZone(tz, -5*3600), nil
	case "America/Los_Angeles":
		return time.FixedZone(tz, -8*3600), nil
	case "Europe/London":
		return time.FixedZone(tz, 0), nil
	case "Europe/Berlin", "Europe/Paris":
		return time.FixedZone(tz, 1*3600), nil
	}
	return nil, err
}
