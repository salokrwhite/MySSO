package deps

import (
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/config"
	"mysso/backend/internal/crypto"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/geoip"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/store"
)

type atomicMailerProxy struct {
	ptr atomic.Pointer[notify.Mailer]
}

func (p *atomicMailerProxy) store(m notify.Mailer) {
	if m == nil {
		var disabled notify.Mailer = notify.DisabledMailer{}
		p.ptr.Store(&disabled)
		return
	}
	p.ptr.Store(&m)
}

func (p *atomicMailerProxy) load() notify.Mailer {
	if loaded := p.ptr.Load(); loaded != nil && *loaded != nil {
		return *loaded
	}
	return notify.DisabledMailer{}
}

func (p *atomicMailerProxy) Send(to, subject, body string) error {
	return p.load().Send(to, subject, body)
}

func (p *atomicMailerProxy) Enabled() bool {
	return p.load().Enabled()
}

type atomicSMSProxy struct {
	ptr atomic.Pointer[notify.SMSSender]
}

func (p *atomicSMSProxy) store(s notify.SMSSender) {
	if s == nil {
		var disabled notify.SMSSender = notify.DisabledSMSSender{}
		p.ptr.Store(&disabled)
		return
	}
	p.ptr.Store(&s)
}

func (p *atomicSMSProxy) load() notify.SMSSender {
	if loaded := p.ptr.Load(); loaded != nil && *loaded != nil {
		return *loaded
	}
	return notify.DisabledSMSSender{}
}

func (p *atomicSMSProxy) Send(phone, purpose, content string, options notify.SendOptions) error {
	return p.load().Send(phone, purpose, content, options)
}

func (p *atomicSMSProxy) Enabled() bool {
	return p.load().Enabled()
}

type Deps struct {
	Cfg   *config.Config
	Store store.Store
	JWT   *crypto.JWTManager
	Mail  notify.Mailer
	SMS   notify.SMSSender
	GeoIP geoip.Locator

	runtimeMu       sync.RWMutex
	mailProxy       *atomicMailerProxy
	smsProxy        *atomicSMSProxy
	verifyCodeTTLNs atomic.Int64
	smsCfgSnap      atomic.Pointer[config.SMSConfig]
	smtpCfgSnap     atomic.Pointer[config.SMTPConfig]
	redisCfgSnap    atomic.Pointer[config.RedisConfig]
	telemetryOnce   sync.Once
	telemetryQueue  chan func()
}

const (
	telemetryQueueCapacity = 8192
	telemetryWorkerCount   = 4
)

// InitAtomicRuntime wraps Mail, SMS, and mutable delivery configs behind lock-free atomic pointers
// and starts bounded background telemetry workers so concurrent HTTP goroutines never suffer torn
// interface headers or block on non-critical audit/log writes.
func (d *Deps) InitAtomicRuntime() {
	mp := &atomicMailerProxy{}
	mp.store(d.Mail)
	d.mailProxy = mp
	d.Mail = mp

	sp := &atomicSMSProxy{}
	sp.store(d.SMS)
	d.smsProxy = sp
	d.SMS = sp

	d.telemetryOnce.Do(func() {
		q := make(chan func(), telemetryQueueCapacity)
		for i := 0; i < telemetryWorkerCount; i++ {
			go func() {
				for fn := range q {
					if fn != nil {
						fn()
					}
				}
			}()
		}
		d.telemetryQueue = q
	})

	if d.Cfg != nil {
		ttl := d.Cfg.SMTP.VerificationCodeTTL
		if ttl <= 0 {
			ttl = time.Duration(appdefaults.DefaultVerificationCodeTTLMinutes) * time.Minute
		}
		d.verifyCodeTTLNs.Store(int64(ttl))
		smsCopy := d.Cfg.SMS
		d.smsCfgSnap.Store(&smsCopy)
		smtpCopy := d.Cfg.SMTP
		d.smtpCfgSnap.Store(&smtpCopy)
		redisCopy := d.Cfg.Redis
		d.redisCfgSnap.Store(&redisCopy)
	}
}

func (d *Deps) VerificationCodeTTL() time.Duration {
	if ns := d.verifyCodeTTLNs.Load(); ns > 0 {
		return time.Duration(ns)
	}
	if d.Cfg != nil && d.Cfg.SMTP.VerificationCodeTTL > 0 {
		return d.Cfg.SMTP.VerificationCodeTTL
	}
	return time.Duration(appdefaults.DefaultVerificationCodeTTLMinutes) * time.Minute
}

func (d *Deps) GetSMSConfig() config.SMSConfig {
	if snap := d.smsCfgSnap.Load(); snap != nil {
		return *snap
	}
	if d.Cfg != nil {
		d.runtimeMu.RLock()
		cp := d.Cfg.SMS
		d.runtimeMu.RUnlock()
		return cp
	}
	return config.SMSConfig{}
}

func (d *Deps) GetSMTPConfig() config.SMTPConfig {
	if snap := d.smtpCfgSnap.Load(); snap != nil {
		return *snap
	}
	if d.Cfg != nil {
		d.runtimeMu.RLock()
		cp := d.Cfg.SMTP
		d.runtimeMu.RUnlock()
		return cp
	}
	return config.SMTPConfig{}
}

func (d *Deps) GetRedisConfig() config.RedisConfig {
	if snap := d.redisCfgSnap.Load(); snap != nil {
		return *snap
	}
	if d.Cfg != nil {
		d.runtimeMu.RLock()
		cp := d.Cfg.Redis
		d.runtimeMu.RUnlock()
		return cp
	}
	return config.RedisConfig{}
}

func (d *Deps) UpdateRuntimeRedisConfig(redisCfg config.RedisConfig) {
	redisCopy := redisCfg
	d.redisCfgSnap.Store(&redisCopy)
	if d.Cfg != nil {
		d.runtimeMu.Lock()
		d.Cfg.Redis = redisCfg
		d.runtimeMu.Unlock()
	}
}

func (d *Deps) UpdateRuntimeDelivery(smtpCfg config.SMTPConfig, smsCfg config.SMSConfig, redisCfg config.RedisConfig, mailer notify.Mailer, smsSender notify.SMSSender) {
	if smtpCfg.VerificationCodeTTL > 0 {
		d.verifyCodeTTLNs.Store(int64(smtpCfg.VerificationCodeTTL))
	}
	smtpCopy := smtpCfg
	d.smtpCfgSnap.Store(&smtpCopy)
	smsCopy := smsCfg
	d.smsCfgSnap.Store(&smsCopy)
	redisCopy := redisCfg
	d.redisCfgSnap.Store(&redisCopy)

	if d.mailProxy != nil {
		d.mailProxy.store(mailer)
	}
	if d.smsProxy != nil {
		d.smsProxy.store(smsSender)
	}
	if d.Cfg != nil {
		d.runtimeMu.Lock()
		if d.mailProxy == nil {
			d.Mail = mailer
		}
		if d.smsProxy == nil {
			d.SMS = smsSender
		}
		d.Cfg.SMTP = smtpCfg
		d.Cfg.SMS = smsCfg
		d.Cfg.Redis = redisCfg
		d.runtimeMu.Unlock()
	}
}

func (d *Deps) LookupUserEmailByID(userID string) string {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return ""
	}
	user, err := d.Store.GetUser(userID)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(user.Email)
}

func (d *Deps) LookupUserEmailByEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return ""
	}
	user, err := d.Store.FindUserByEmail(email)
	if err != nil {
		return email
	}
	return strings.TrimSpace(user.Email)
}

func (d *Deps) LookupUserEmailByPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return ""
	}
	user, err := d.Store.FindUserByPhone(phone)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(user.Email)
}

var (
	sixDigitOTPPattern     = regexp.MustCompile(`(^|[^\d])\d{6}([^\d]|$)`)
	magicTokenQueryPattern = regexp.MustCompile(`magic_token=[A-Za-z0-9._~%-]+`)
)

const (
	totpSecretKeyPurpose    = "mysso:totp-secret:v1"
	magicLinkPollKeyPurpose = "mysso:magic-link-poll:v1"
)

func (d *Deps) MagicLinkPollSigningKey() []byte {
	if d != nil && d.Cfg != nil && strings.TrimSpace(d.Cfg.HTTP.DeviceCookieSecret) != "" {
		return crypto.DeriveKeyFromMaterial(magicLinkPollKeyPurpose, strings.TrimSpace(d.Cfg.HTTP.DeviceCookieSecret))
	}
	if d != nil && d.JWT != nil {
		if key, err := d.JWT.DeriveSymmetricKey(magicLinkPollKeyPurpose); err == nil && len(key) == 32 {
			return key
		}
	}
	return crypto.DeriveKeyFromMaterial(magicLinkPollKeyPurpose, "mysso-dev-fallback-magic-poll-key")
}

func (d *Deps) totpEncryptionKeys() [][]byte {
	keys := make([][]byte, 0, 2)
	if d != nil && d.Cfg != nil && strings.TrimSpace(d.Cfg.HTTP.DeviceCookieSecret) != "" {
		keys = append(keys, crypto.DeriveKeyFromMaterial(totpSecretKeyPurpose, strings.TrimSpace(d.Cfg.HTTP.DeviceCookieSecret)))
	}
	if d != nil && d.JWT != nil {
		if key, err := d.JWT.DeriveSymmetricKey(totpSecretKeyPurpose); err == nil && len(key) == 32 {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		keys = append(keys, crypto.DeriveKeyFromMaterial(totpSecretKeyPurpose, "mysso-dev-fallback-totp-key"))
	}
	return keys
}

func (d *Deps) EncryptTOTPSecret(plaintext string) (string, error) {
	keys := d.totpEncryptionKeys()
	return crypto.EncryptSecretWithKey(keys[0], plaintext)
}

func (d *Deps) DecryptTOTPSecret(stored string) (string, error) {
	var lastErr error
	for _, key := range d.totpEncryptionKeys() {
		decrypted, err := crypto.DecryptSecretWithKey(key, stored)
		if err == nil {
			return decrypted, nil
		}
		lastErr = err
	}
	return "", lastErr
}

// RedactVerificationCodes masks 6-digit verification codes and magic_token query values in send log payloads so send_logs readers cannot hijack accounts.
func RedactVerificationCodes(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	trimmed = magicTokenQueryPattern.ReplaceAllString(trimmed, "magic_token=******")
	for i := 0; i < 2; i++ {
		trimmed = sixDigitOTPPattern.ReplaceAllStringFunc(trimmed, func(match string) string {
			runes := []rune(match)
			start := 0
			end := len(runes)
			if start < end && (runes[start] < '0' || runes[start] > '9') {
				start++
			}
			if end > start && (runes[end-1] < '0' || runes[end-1] > '9') {
				end--
			}
			return string(runes[:start]) + "******" + string(runes[end:])
		})
	}
	return trimmed
}

func (d *Deps) EnqueueAsyncTelemetry(fn func()) {
	if fn == nil {
		return
	}
	if d != nil && d.telemetryQueue != nil {
		select {
		case d.telemetryQueue <- fn:
			return
		default:
			// Fallback to synchronous execution under backpressure so zero telemetry/audit events are dropped.
		}
	}
	fn()
}

func (d *Deps) AppendEmailSendLog(targetEmail, content, accountEmail string) {
	entry := domain.EmailSendLog{
		ID:           uuid.NewString(),
		TargetEmail:  strings.TrimSpace(targetEmail),
		Content:      RedactVerificationCodes(content),
		AccountEmail: strings.TrimSpace(accountEmail),
		CreatedAt:    time.Now().UTC(),
	}
	d.EnqueueAsyncTelemetry(func() {
		d.Store.AppendEmailSendLog(entry)
	})
}

func (d *Deps) AppendPhoneSendLog(targetPhone, content, accountEmail string) {
	entry := domain.PhoneSendLog{
		ID:           uuid.NewString(),
		TargetPhone:  strings.TrimSpace(targetPhone),
		Content:      RedactVerificationCodes(content),
		AccountEmail: strings.TrimSpace(accountEmail),
		CreatedAt:    time.Now().UTC(),
	}
	d.EnqueueAsyncTelemetry(func() {
		d.Store.AppendPhoneSendLog(entry)
	})
}

func (d *Deps) ResolveFirstPartyClientID() string {
	if d == nil {
		return ""
	}
	if d.Store != nil {
		if values, err := d.Store.GetSettings("oidc_first_party_client_id"); err == nil {
			if configured := strings.TrimSpace(values["oidc_first_party_client_id"]); configured != "" {
				return configured
			}
		}
	}
	if d.Cfg != nil {
		return strings.TrimSpace(d.Cfg.OIDC.FirstPartyClientID)
	}
	return ""
}

func (d *Deps) AppendUserOperationLog(userID, action, targetID string, detail map[string]any) {
	d.AppendUserOperationLogAt(userID, action, targetID, time.Now().UTC(), func() map[string]any {
		return detail
	})
}

func (d *Deps) AppendUserOperationLogAt(userID, action, targetID string, createdAt time.Time, buildDetail func() map[string]any) {
	userID = strings.TrimSpace(userID)
	action = strings.TrimSpace(action)
	if userID == "" || action == "" {
		return
	}
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	id := uuid.NewString()
	target := strings.TrimSpace(targetID)
	d.EnqueueAsyncTelemetry(func() {
		var detail map[string]any
		if buildDetail != nil {
			detail = buildDetail()
		}
		d.Store.AppendUserOperationLog(domain.UserOperationLog{
			ID:        id,
			UserID:    userID,
			Action:    action,
			TargetID:  target,
			Detail:    detail,
			CreatedAt: createdAt,
		})
	})
}
