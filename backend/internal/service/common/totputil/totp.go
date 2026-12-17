package totputil

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/settings"
)

type SetupPayload struct {
	SetupToken  string `json:"setup_token"`
	Secret      string `json:"secret"`
	OTPAuthURL  string `json:"otpauth_url"`
	Issuer      string `json:"issuer"`
	AccountName string `json:"account_name"`
}

func ResolveIssuer(cfg *settings.SettingsService) string {
	if cfg != nil {
		if sys, err := cfg.GetSystemSettingsReadOnly(); err == nil && sys != nil && strings.TrimSpace(sys.SiteName) != "" {
			return strings.TrimSpace(sys.SiteName)
		}
	}
	return appdefaults.DefaultSiteName
}

func ResolveAccountName(user domain.User) string {
	accountName := strings.TrimSpace(user.Email)
	if accountName == "" {
		accountName = strings.TrimSpace(user.DisplayName)
	}
	if accountName == "" {
		accountName = user.ID
	}
	return accountName
}

func BeginSetup(
	d *deps.Deps,
	cfg *settings.SettingsService,
	user domain.User,
	namespace, keyPrefix string,
	ttl time.Duration,
) (SetupPayload, error) {
	secret, err := crypto.GenerateTOTPSecret()
	if err != nil {
		return SetupPayload{}, err
	}
	encrypted, err := d.EncryptTOTPSecret(secret)
	if err != nil {
		return SetupPayload{}, err
	}
	setupToken := uuid.NewString()
	runtimekv.Default().SetEphemeral(namespace, strings.TrimSpace(keyPrefix)+":"+setupToken, []byte(encrypted), ttl)

	issuer := ResolveIssuer(cfg)
	accountName := ResolveAccountName(user)
	return SetupPayload{
		SetupToken:  setupToken,
		Secret:      secret,
		OTPAuthURL:  crypto.BuildOTPAuthURI(issuer, accountName, secret),
		Issuer:      issuer,
		AccountName: accountName,
	}, nil
}

func LoadSetupSecret(d *deps.Deps, namespace, ephemeralKey string) (encryptedSecret string, plainSecret string, err error) {
	encryptedBytes, ok := runtimekv.Default().GetEphemeral(namespace, ephemeralKey)
	if !ok || len(encryptedBytes) == 0 {
		return "", "", fmt.Errorf("totp setup session expired, please generate a new QR code")
	}
	secret, err := d.DecryptTOTPSecret(string(encryptedBytes))
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", "", fmt.Errorf("invalid totp setup secret")
	}
	return string(encryptedBytes), secret, nil
}

func VerifyOrConsumeRecoveryCode(
	d *deps.Deps,
	aud authutil.AttemptAuditor,
	user domain.User,
	code, errMessage, recoveryAuditContext string,
) error {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return fmt.Errorf("%s", errMessage)
	}
	if len(trimmed) == 6 {
		secret, err := d.DecryptTOTPSecret(user.MFASecret)
		if err != nil || strings.TrimSpace(secret) == "" {
			return fmt.Errorf("%s", errMessage)
		}
		matchedStep, ok := crypto.VerifyTOTPAt(secret, trimmed, time.Now().UTC(), user.TOTPLastStep)
		if !ok {
			return fmt.Errorf("%s", errMessage)
		}
		claimed, err := d.Store.ClaimUserTOTPStep(user.ID, matchedStep)
		if err != nil || !claimed {
			return fmt.Errorf("%s", errMessage)
		}
		return nil
	}
	codeHash, ok := crypto.HashRecoveryCode(trimmed)
	if !ok {
		return fmt.Errorf("%s", errMessage)
	}
	remaining, err := d.Store.ConsumeUserMFARecoveryCode(user.ID, codeHash)
	if err != nil {
		return fmt.Errorf("%s", errMessage)
	}
	meta := map[string]any{
		"context":   recoveryAuditContext,
		"remaining": remaining,
	}
	if aud != nil {
		aud.Record(user.ID, user.Role, "user.mfa.recovery_code.used", user.ID, meta)
	}
	d.AppendUserOperationLog(user.ID, "user.mfa.recovery_code.used", user.ID, meta)
	return nil
}
