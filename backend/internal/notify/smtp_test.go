package notify

import (
	"net"
	"strings"
	"testing"
)

func TestBuildMultipartEmailMessageAndHTMLSafety(t *testing.T) {
	subject := "[MySSO] 批准登录 <script>alert(1)</script>"
	body := "你好，\n\n登录账号：user@example.com\n发起 IP：2409:8a28::1\n本次登录核对码：1234567\n\nhttps://account.anteasy.com/login/magic?magic_token=tok_abc&locale=zh-CN\n\n<b>not raw html</b>"

	raw, err := buildMultipartEmailMessage("noreply@example.com", "user@example.com", subject, body)
	if err != nil {
		t.Fatalf("buildMultipartEmailMessage failed: %v", err)
	}
	msg := string(raw)
	if !strings.Contains(msg, "Content-Type: multipart/alternative;") {
		t.Fatalf("expected multipart/alternative header, got:\n%s", msg)
	}
	if !strings.Contains(msg, "Content-Type: text/plain; charset=UTF-8") || !strings.Contains(msg, "Content-Type: text/html; charset=UTF-8") {
		t.Fatalf("expected both text/plain and text/html parts, got:\n%s", msg)
	}

	rendered := renderSafeEmailHTML(subject, body)
	if strings.Contains(rendered, "<script>") || strings.Contains(rendered, "<b>not raw html</b>") {
		t.Fatalf("HTML injection not escaped in rendered email:\n%s", rendered)
	}
	if !strings.Contains(rendered, "&lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(rendered, "&lt;b&gt;not raw html&lt;/b&gt;") {
		t.Fatalf("expected escaped HTML entities in rendered email:\n%s", rendered)
	}
	if !strings.Contains(rendered, `href="https://account.anteasy.com/login/magic?magic_token=tok_abc&amp;locale=zh-CN"`) {
		t.Fatalf("expected clickable magic link anchor in HTML:\n%s", rendered)
	}
	if !strings.Contains(rendered, "前往批准登录") {
		t.Fatalf("expected Chinese CTA button label in HTML:\n%s", rendered)
	}
}

func TestIsBlockedOutboundTargetIPBlocksLinuxThisNetworkLoopback(t *testing.T) {
	strictPolicy := OutboundIPPolicy{AllowLoopback: false, AllowPrivate: false}
	smtpPolicy := OutboundIPPolicy{AllowLoopback: false, AllowPrivate: true}

	for _, blocked := range []string{"0.0.0.0", "0.0.0.1", "::ffff:0.0.0.1", "127.0.0.1", "169.254.169.254", "100.100.100.200"} {
		ip := net.ParseIP(blocked)
		if !IsBlockedOutboundTargetIP(ip, strictPolicy) {
			t.Fatalf("expected %s to be blocked under strict outbound policy", blocked)
		}
		if !IsBlockedOutboundTargetIP(ip, smtpPolicy) {
			t.Fatalf("expected %s to be blocked under SMTP outbound policy", blocked)
		}
	}
	if !IsBlockedOutboundTargetIP(net.ParseIP("198.18.0.1"), strictPolicy) {
		t.Fatalf("expected 198.18.0.1 benchmark range to be blocked when AllowPrivate=false")
	}
	if IsBlockedOutboundTargetIP(net.ParseIP("10.0.0.10"), smtpPolicy) {
		t.Fatalf("expected private LAN SMTP host 10.0.0.10 to remain allowed when AllowPrivate=true")
	}
}
