package auth_test

import (
	"testing"
	"time"

	"mysso/backend/internal/config"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/auth"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"mysso/backend/internal/store/memory"
)

func TestQRLoginRequiresScanSameUserAndBindsDesktopDeviceKey(t *testing.T) {
	st := memory.NewStore()
	cfg := config.Default()
	d := &deps.Deps{Cfg: &cfg, Store: st}
	auditSvc := audit.New(d)
	settingsSvc := settings.New(d)
	riskSvc := risk.New(d)
	authSvc := auth.New(d, auditSvc, settingsSvc, nil, riskSvc)

	_ = st.UpsertSettings(map[string]string{
		"enable_qr_login": "true",
	})
	settingsSvc.InvalidateCache()

	var userA, userB domain.User
	for _, u := range st.ListUsers() {
		if u.Role == domain.RoleUser {
			userA = u
		} else if u.Role == domain.RoleDeveloper {
			userB = u
		}
	}

	now := time.Now().UTC()
	sessA := domain.Session{
		Token:           "sess_mobile_a",
		UserID:          userA.ID,
		Role:            userA.Role,
		AuthenticatedAt: now,
		ACR:             "urn:mysso:acr:password",
		ExpiresAt:       now.Add(time.Hour),
	}
	sessB := domain.Session{
		Token:           "sess_mobile_b",
		UserID:          userB.ID,
		Role:            userB.Role,
		AuthenticatedAt: now,
		ACR:             "urn:mysso:acr:password",
		ExpiresAt:       now.Add(time.Hour),
	}
	_ = st.CreateSession(sessA)
	_ = st.CreateSession(sessB)

	desktopKeyID := "desktop-key-001"
	desktopPubKey := "desktop-public-key-pem"
	created, err := authSvc.CreateQRLoginChallengeWithContext(
		"203.0.113.10",
		"Mozilla/5.0 DesktopBrowser",
		"fp-desktop-xyz",
		settings.DeviceBindingInput{KeyID: desktopKeyID, PublicKey: desktopPubKey},
	)
	if err != nil {
		t.Fatalf("create qr challenge: %v", err)
	}

	// 1. Confirming directly while still "pending" MUST be rejected.
	if _, err := authSvc.ConfirmQRLogin(created.ScanToken, sessA.Token, "198.51.100.2", "MobileApp", true); err == nil {
		t.Fatalf("expected ConfirmQRLogin to reject pending challenge before scan")
	}

	// 2. Scan by userA returns requester desktop IP and User-Agent context.
	scanned, err := authSvc.ScanQRLogin(created.ScanToken, sessA.Token)
	if err != nil {
		t.Fatalf("scan qr challenge: %v", err)
	}
	if scanned.RequesterIP != "203.0.113.10" || scanned.RequesterUserAgent != "Mozilla/5.0 DesktopBrowser" {
		t.Fatalf("expected requester desktop context, got ip=%q ua=%q", scanned.RequesterIP, scanned.RequesterUserAgent)
	}

	// 3. Different userB trying to confirm userA's scanned challenge MUST be rejected.
	if _, err := authSvc.ConfirmQRLogin(created.ScanToken, sessB.Token, "198.51.100.3", "MobileApp", true); err == nil {
		t.Fatalf("expected ConfirmQRLogin to reject mismatched user")
	}

	// 4. Confirming by userA with a different mobile device binding MUST bind the DESKTOP key, not mobile's!
	confirmed, err := authSvc.ConfirmQRLogin(
		created.ScanToken,
		sessA.Token,
		"198.51.100.2",
		"MobileApp",
		true,
		settings.DeviceBindingInput{KeyID: "mobile-key-999", PublicKey: "mobile-pub-key"},
	)
	if err != nil {
		t.Fatalf("confirm qr challenge: %v", err)
	}
	if confirmed.Session.DeviceKeyID != desktopKeyID || confirmed.Session.DevicePublicKey != desktopPubKey {
		t.Fatalf("expected issued desktop session to bind desktop device key (%s), got keyID=%q pub=%q",
			desktopKeyID, confirmed.Session.DeviceKeyID, confirmed.Session.DevicePublicKey)
	}
}

func TestVerificationCodeSaveInvalidatesPreviousPendingCodes(t *testing.T) {
	st := memory.NewStore()
	now := time.Now().UTC()
	code1 := domain.EmailVerificationCode{
		ID:        "vc_1",
		Email:     "alice@example.com",
		Purpose:   "register",
		Code:      "111111",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	}
	code2 := domain.EmailVerificationCode{
		ID:        "vc_2",
		Email:     "alice@example.com",
		Purpose:   "register",
		Code:      "222222",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now.Add(time.Second),
	}
	if err := st.SaveEmailVerificationCode(code1); err != nil {
		t.Fatalf("save code1: %v", err)
	}
	if err := st.SaveEmailVerificationCode(code2); err != nil {
		t.Fatalf("save code2: %v", err)
	}
	if _, err := st.GetEmailVerificationCode("alice@example.com", "register", "111111"); err == nil {
		t.Fatalf("expected old verification code1 to be invalidated when code2 is issued")
	}
	if _, err := st.GetEmailVerificationCode("alice@example.com", "register", "222222"); err != nil {
		t.Fatalf("expected newest verification code2 to remain valid, got %v", err)
	}
}
