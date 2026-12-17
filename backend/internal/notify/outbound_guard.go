package notify

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

type OutboundIPPolicy struct {
	AllowLoopback bool
	AllowPrivate  bool
}

var (
	thisNetV4Prefix   = netip.MustParsePrefix("0.0.0.0/8")
	cgnatPrefix       = netip.MustParsePrefix("100.64.0.0/10")
	linkLocalV4Range  = netip.MustParsePrefix("169.254.0.0/16")
	benchmarkV4Prefix = netip.MustParsePrefix("198.18.0.0/15")
	reservedV4Prefix  = netip.MustParsePrefix("240.0.0.0/4")
)

func IsBlockedOutboundTargetIP(ip net.IP, policy OutboundIPPolicy) bool {
	if ip == nil {
		return true
	}
	if ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	if !policy.AllowLoopback && ip.IsLoopback() {
		return true
	}
	if !policy.AllowPrivate && ip.IsPrivate() {
		return true
	}
	// Alibaba Cloud metadata IP 100.100.100.200 (and full CGNAT range when private IPs are blocked)
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] == 100 && ip4[2] == 100 && ip4[3] == 200 {
		return true
	}
	if addr, ok := netip.AddrFromSlice(ip); ok {
		addr = addr.Unmap()
		if linkLocalV4Range.Contains(addr) {
			return true
		}
		// RFC 1122 "this network" 0.0.0.0/8 routes to local loopback on Linux kernels.
		if !policy.AllowLoopback && thisNetV4Prefix.Contains(addr) {
			return true
		}
		if !policy.AllowPrivate && (cgnatPrefix.Contains(addr) || benchmarkV4Prefix.Contains(addr) || reservedV4Prefix.Contains(addr)) {
			return true
		}
	}
	return false
}

func isMetadataOrInvalidSMTPTargetIP(ip net.IP) bool {
	return IsBlockedOutboundTargetIP(ip, OutboundIPPolicy{
		AllowLoopback: false,
		AllowPrivate:  true,
	})
}

// ValidateSafeSMTPHostPort validates SMTP host & port and blocks loopback, cloud metadata, and control chars.
func ValidateSafeSMTPHostPort(host, port string) error {
	host = strings.TrimSpace(host)
	port = strings.TrimSpace(port)
	if host == "" {
		return nil
	}
	if strings.ContainsAny(host, "\r\n\x00 \t/?#@\\:") {
		return fmt.Errorf("smtp host must be a valid hostname or IP without scheme, port, or path")
	}
	lowerHost := strings.ToLower(host)
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return fmt.Errorf("smtp host cannot target localhost")
	}
	if ip := net.ParseIP(host); ip != nil && isMetadataOrInvalidSMTPTargetIP(ip) {
		return fmt.Errorf("smtp host IP is not permitted")
	}
	if port != "" {
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return fmt.Errorf("smtp port must be between 1 and 65535")
		}
	}
	return nil
}

func dialSafeSMTP(host, port string, timeout time.Duration) (net.Conn, error) {
	if err := ValidateSafeSMTPHostPort(host, port); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, strings.TrimSpace(host))
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("failed to resolve smtp host")
	}
	dialer := &net.Dialer{Timeout: timeout}
	for _, candidate := range ips {
		if isMetadataOrInvalidSMTPTargetIP(candidate.IP) {
			return nil, fmt.Errorf("smtp host resolved to a restricted address")
		}
	}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ips[0].IP.String(), strings.TrimSpace(port)))
	if err != nil {
		return nil, sanitizeSMTPError("connect", err)
	}
	return conn, nil
}

// sanitizeSMTPError prevents raw non-SMTP TCP service banners (e.g. Redis/SSH/HTTP internal responses)
// from being reflected in error strings returned to admin clients.
func sanitizeSMTPError(stage string, err error) error {
	if err == nil {
		return nil
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("smtp %s timed out", stage)
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "restricted address") || strings.Contains(msg, "not permitted") || strings.Contains(msg, "localhost"):
		return fmt.Errorf("smtp target address is not permitted")
	case strings.Contains(msg, "connection refused"):
		return fmt.Errorf("smtp connection refused")
	case strings.Contains(msg, "tls") || strings.Contains(msg, "certificate"):
		return fmt.Errorf("smtp TLS handshake failed")
	case stage == "auth":
		return fmt.Errorf("smtp authentication failed")
	case stage == "greeting":
		return fmt.Errorf("smtp server did not return a valid SMTP greeting")
	default:
		return fmt.Errorf("smtp %s failed", stage)
	}
}

// ValidateSafeAliyunEndpoint restricts Aliyun SMS API endpoints strictly to official *.aliyuncs.com hosts.
func ValidateSafeAliyunEndpoint(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" || trimmed == "dysmsapi.aliyuncs.com" {
		return "dypnsapi.aliyuncs.com", nil
	}
	if strings.ContainsAny(trimmed, "\r\n\x00 \t/?#@\\:") || strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("aliyun sms endpoint must be a valid *.aliyuncs.com hostname without scheme, port, or path")
	}
	if !strings.HasSuffix(trimmed, ".aliyuncs.com") {
		return "", fmt.Errorf("aliyun sms endpoint must belong to *.aliyuncs.com")
	}
	return trimmed, nil
}
