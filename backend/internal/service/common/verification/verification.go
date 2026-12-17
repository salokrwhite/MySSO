package verification

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/service/common/authutil"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/settings"
)

type CodeStore interface {
	GetEmailVerificationCode(email, purpose, code string) (domain.EmailVerificationCode, error)
	IncrementEmailVerificationCodeAttempt(email, purpose string, maxAttempts int) error
	ConsumeEmailVerificationCode(id string) error
	GetSMSVerificationCode(phone, purpose, code string) (domain.SMSVerificationCode, error)
	IncrementSMSVerificationCodeAttempt(phone, purpose string, maxAttempts int) error
	ConsumeSMSVerificationCode(id string) error
}

const DefaultMaxCodeAttempts = 5

func SendEmailCode(d *deps.Deps, cfg *settings.SettingsService, email, country, purpose, logUserEmail string) (int, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	country = strings.ToUpper(strings.TrimSpace(country))
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !d.Mail.Enabled() {
		return 0, fmt.Errorf("smtp not configured")
	}

	cooldownSeconds := cfg.GetVerificationCodeCooldownSeconds()
	dailyLimit := cfg.GetVerificationCodeDailyLimit()
	now := time.Now().UTC()
	if dailyLimit.Email > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		count, err := d.Store.CountEmailVerificationCodes(email, startAt, endAt)
		if err != nil {
			return 0, err
		}
		if count >= dailyLimit.Email {
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	}
	if cooldownSeconds > 0 {
		if latest, err := d.Store.GetLatestEmailVerificationCode(email, purpose); err == nil {
			nextAvailableAt := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
			if nextAvailableAt.After(now) {
				remaining := int(nextAvailableAt.Sub(now).Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: remaining}
			}
		}
		if ok, rem := authutil.DefaultAttemptLimiter.ReserveCooldown("email", email, purpose, cooldownSeconds); !ok {
			return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
		}
	}
	clearEmailCooldown := func() {
		if cooldownSeconds > 0 {
			authutil.DefaultAttemptLimiter.ClearCooldown("email", email, purpose)
		}
	}

	code, err := authutil.GenerateNumericCode(6)
	if err != nil {
		clearEmailCooldown()
		return 0, err
	}
	record := domain.EmailVerificationCode{
		ID:        uuid.NewString(),
		Email:     email,
		Country:   country,
		Purpose:   purpose,
		Code:      code,
		ExpiresAt: now.Add(d.VerificationCodeTTL()),
		Consumed:  false,
		CreatedAt: now,
	}
	_ = d.Store.InvalidateEmailVerificationCodes(email, purpose)
	if dailyLimit.Email > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		saved, err := d.Store.SaveEmailVerificationCodeWithinDailyLimit(record, startAt, endAt, dailyLimit.Email)
		if err != nil {
			clearEmailCooldown()
			return 0, err
		}
		if !saved {
			clearEmailCooldown()
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	} else if err := d.Store.SaveEmailVerificationCode(record); err != nil {
		clearEmailCooldown()
		return 0, err
	}

	subject, body := cfg.BuildVerificationEmailContent(purpose, email, country, code)
	if err := d.Mail.Send(email, subject, body); err != nil {
		clearEmailCooldown()
		return 0, err
	}
	resolvedLogEmail := strings.TrimSpace(logUserEmail)
	if resolvedLogEmail == "" {
		resolvedLogEmail = d.LookupUserEmailByEmail(email)
	}
	d.AppendEmailSendLog(email, fmt.Sprintf("主题：%s\n%s", subject, body), resolvedLogEmail)
	return cooldownSeconds, nil
}

func SendSMSCode(d *deps.Deps, cfg *settings.SettingsService, phone, purpose, logUserEmail string) (int, error) {
	phone = strings.TrimSpace(phone)
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !d.SMS.Enabled() {
		return 0, fmt.Errorf("sms not configured")
	}

	cooldownSeconds := cfg.GetVerificationCodeCooldownSeconds()
	dailyLimit := cfg.GetVerificationCodeDailyLimit()
	now := time.Now().UTC()
	if dailyLimit.SMS > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		count, err := d.Store.CountSMSVerificationCodes(phone, startAt, endAt)
		if err != nil {
			return 0, err
		}
		if count >= dailyLimit.SMS {
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	}
	if cooldownSeconds > 0 {
		if latest, err := d.Store.GetLatestSMSVerificationCode(phone, purpose); err == nil {
			nextAvailableAt := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
			if nextAvailableAt.After(now) {
				remaining := int(nextAvailableAt.Sub(now).Seconds())
				if remaining < 1 {
					remaining = 1
				}
				return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: remaining}
			}
		}
		if ok, rem := authutil.DefaultAttemptLimiter.ReserveCooldown("sms", phone, purpose, cooldownSeconds); !ok {
			return cooldownSeconds, &settings.VerificationCooldownError{RetryAfterSeconds: rem}
		}
	}
	clearSMSCooldown := func() {
		if cooldownSeconds > 0 {
			authutil.DefaultAttemptLimiter.ClearCooldown("sms", phone, purpose)
		}
	}

	code, err := authutil.GenerateNumericCode(6)
	if err != nil {
		clearSMSCooldown()
		return 0, err
	}
	ttl := d.VerificationCodeTTL()
	record := domain.SMSVerificationCode{
		ID:        uuid.NewString(),
		Phone:     phone,
		Purpose:   purpose,
		Code:      code,
		ExpiresAt: now.Add(ttl),
		Consumed:  false,
		CreatedAt: now,
	}
	_ = d.Store.InvalidateSMSVerificationCodes(phone, purpose)
	if dailyLimit.SMS > 0 {
		startAt, endAt := settings.ChinaDayRange(now)
		saved, err := d.Store.SaveSMSVerificationCodeWithinDailyLimit(record, startAt, endAt, dailyLimit.SMS)
		if err != nil {
			clearSMSCooldown()
			return 0, err
		}
		if !saved {
			clearSMSCooldown()
			return cooldownSeconds, settings.VerificationDailyLimitError(now)
		}
	} else if err := d.Store.SaveSMSVerificationCode(record); err != nil {
		clearSMSCooldown()
		return 0, err
	}

	content := cfg.BuildSMSVerificationContent(purpose, phone, code)
	if err := d.SMS.Send(phone, purpose, content, notify.SendOptions{
		Code:    code,
		Minutes: int(ttl.Minutes()),
	}); err != nil {
		clearSMSCooldown()
		return 0, err
	}
	resolvedLogEmail := strings.TrimSpace(logUserEmail)
	if resolvedLogEmail == "" {
		resolvedLogEmail = d.LookupUserEmailByPhone(phone)
	}
	d.AppendPhoneSendLog(phone, content, resolvedLogEmail)
	return cooldownSeconds, nil
}

// LookupEmail validates an email OTP without consuming it yet.
// On failure, it increments the code's attempt counter (up to DefaultMaxCodeAttempts),
// invokes onInvalid (if provided, returning any rate-limit error first), and returns invalidMessage.
func LookupEmail(
	st CodeStore,
	email, purpose, code, invalidMessage string,
	onInvalid func() error,
) (domain.EmailVerificationCode, error) {
	target := strings.ToLower(strings.TrimSpace(email))
	normPurpose := strings.ToLower(strings.TrimSpace(purpose))
	record, err := st.GetEmailVerificationCode(target, normPurpose, strings.TrimSpace(code))
	if err != nil {
		_ = st.IncrementEmailVerificationCodeAttempt(target, normPurpose, DefaultMaxCodeAttempts)
		if onInvalid != nil {
			if limitErr := onInvalid(); limitErr != nil {
				return domain.EmailVerificationCode{}, limitErr
			}
		}
		return domain.EmailVerificationCode{}, fmt.Errorf("%s", invalidMessage)
	}
	return record, nil
}

// LookupSMS validates an SMS OTP without consuming it yet.
// On failure, it increments the code's attempt counter (up to DefaultMaxCodeAttempts),
// invokes onInvalid (if provided, returning any rate-limit error first), and returns invalidMessage.
func LookupSMS(
	st CodeStore,
	phone, purpose, code, invalidMessage string,
	onInvalid func() error,
) (domain.SMSVerificationCode, error) {
	target := strings.TrimSpace(phone)
	normPurpose := strings.ToLower(strings.TrimSpace(purpose))
	record, err := st.GetSMSVerificationCode(target, normPurpose, strings.TrimSpace(code))
	if err != nil {
		_ = st.IncrementSMSVerificationCodeAttempt(target, normPurpose, DefaultMaxCodeAttempts)
		if onInvalid != nil {
			if limitErr := onInvalid(); limitErr != nil {
				return domain.SMSVerificationCode{}, limitErr
			}
		}
		return domain.SMSVerificationCode{}, fmt.Errorf("%s", invalidMessage)
	}
	return record, nil
}

func VerifyAndConsumeEmail(
	st CodeStore,
	email, purpose, code, invalidMessage string,
	onInvalid func() error,
) (domain.EmailVerificationCode, error) {
	record, err := LookupEmail(st, email, purpose, code, invalidMessage, onInvalid)
	if err != nil {
		return domain.EmailVerificationCode{}, err
	}
	if err := st.ConsumeEmailVerificationCode(record.ID); err != nil {
		return domain.EmailVerificationCode{}, err
	}
	return record, nil
}

func VerifyAndConsumeSMS(
	st CodeStore,
	phone, purpose, code, invalidMessage string,
	onInvalid func() error,
) (domain.SMSVerificationCode, error) {
	record, err := LookupSMS(st, phone, purpose, code, invalidMessage, onInvalid)
	if err != nil {
		return domain.SMSVerificationCode{}, err
	}
	if err := st.ConsumeSMSVerificationCode(record.ID); err != nil {
		return domain.SMSVerificationCode{}, err
	}
	return record, nil
}
