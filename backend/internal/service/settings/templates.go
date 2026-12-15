package settings

import (
	"fmt"
	"strconv"
	"strings"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/service/common/templateutil"
)

func (s *SettingsService) SendTestEmail(senderUserID, to string) error {
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("test email recipient is required")
	}
	if !s.deps.Mail.Enabled() {
		return fmt.Errorf("smtp not configured")
	}
	subject := "MySSO SMTP Test"
	body := "This is a test email from MySSO system settings."
	if err := s.deps.Mail.Send(to, subject, body); err != nil {
		return err
	}
	s.deps.AppendEmailSendLog(to, fmt.Sprintf("主题：%s\n%s", subject, body), s.deps.LookupUserEmailByID(senderUserID))
	return nil
}

func (s *SettingsService) SendTestSMS(senderUserID, provider, phone, content string) error {
	provider = strings.TrimSpace(provider)
	phone = strings.TrimSpace(phone)
	content = strings.TrimSpace(content)
	if phone == "" {
		return fmt.Errorf("test sms recipient phone is required")
	}
	if content == "" {
		return fmt.Errorf("test sms content is required")
	}
	if len([]rune(content)) > appdefaults.DefaultTestSMSContentMaxLength {
		return fmt.Errorf("test sms content is too long")
	}
	sender := s.deps.SMS
	if provider != "" {
		testConfig := s.deps.GetSMSConfig()
		testConfig.Provider = provider
		sender = notify.NewSMSSender(testConfig)
	}
	if !sender.Enabled() {
		return fmt.Errorf("sms not configured")
	}
	if err := sender.Send(phone, "", content, notify.SendOptions{}); err != nil {
		return err
	}
	s.deps.AppendPhoneSendLog(phone, content, s.deps.LookupUserEmailByID(senderUserID))
	return nil
}

func (s *SettingsService) BuildSMSVerificationContent(purpose, phone, code string) string {
	sys, err := s.GetSystemSettingsReadOnly()
	template := appdefaults.DefaultSMSRegisterTemplate
	signature := appdefaults.DefaultSMSSignature
	ttlMinutes := int(s.deps.VerificationCodeTTL().Minutes())

	if err == nil && sys != nil {
		signature = sys.SMSSignature
		if sys.SMTPVerificationCodeTTLMinute > 0 {
			ttlMinutes = sys.SMTPVerificationCodeTTLMinute
		}
		switch strings.ToLower(strings.TrimSpace(purpose)) {
		case "login", "mfa_login", "login_step_up", "login_mfa_enrollment":
			template = sys.SMSLoginTemplate
		case "reset_password":
			template = sys.SMSResetPasswordTemplate
		case "change_phone", "verify_current_phone", "risk_phone_binding":
			template = sys.SMSBindPhoneTemplate
		case "delete_account":
			template = sys.SMSDeleteAccountTemplate
		default:
			template = sys.SMSRegisterTemplate
		}
	} else {
		switch strings.ToLower(strings.TrimSpace(purpose)) {
		case "login", "mfa_login", "login_step_up", "login_mfa_enrollment":
			template = appdefaults.DefaultSMSLoginTemplate
		case "reset_password":
			template = appdefaults.DefaultSMSResetPasswordTemplate
		case "change_phone", "verify_current_phone", "risk_phone_binding":
			template = appdefaults.DefaultSMSBindPhoneTemplate
		case "delete_account":
			template = appdefaults.DefaultSMSDeleteAccountTemplate
		}
		signature = strings.TrimSpace(s.deps.GetSMSConfig().Signature)
	}

	template = strings.ReplaceAll(template, "{{signature}}", signature)
	template = strings.ReplaceAll(template, "{{code}}", code)
	template = strings.ReplaceAll(template, "{{minutes}}", strconv.Itoa(ttlMinutes))
	template = strings.ReplaceAll(template, "{{phone}}", phone)
	return template
}

func (s *SettingsService) BuildVerificationEmailContent(purpose, email, country, code string) (string, string) {
	subjectTemplate := appdefaults.DefaultLoginCodeSubjectTemplate
	bodyTemplate := appdefaults.DefaultLoginCodeBodyTemplate
	language := verificationEmailLanguage(country)
	sys, err := s.GetSystemSettingsReadOnly()
	ttlMinutes := int(s.deps.VerificationCodeTTL().Minutes())
	if err == nil && sys != nil && sys.SMTPVerificationCodeTTLMinute > 0 {
		ttlMinutes = sys.SMTPVerificationCodeTTLMinute
	}

	switch purpose {
	case "login", "mfa_login", "login_step_up", "login_mfa_enrollment":
		if err == nil && sys != nil {
			if language == "en" {
				subjectTemplate, bodyTemplate = sys.LoginCodeSubjectTemplateEN, sys.LoginCodeBodyTemplateEN
			} else {
				subjectTemplate, bodyTemplate = sys.LoginCodeSubjectTemplate, sys.LoginCodeBodyTemplate
			}
		} else if language == "en" {
			subjectTemplate, bodyTemplate = appdefaults.DefaultLoginCodeSubjectTemplateEN, appdefaults.DefaultLoginCodeBodyTemplateEN
		}
	case "register":
		if err == nil && sys != nil {
			if language == "en" {
				subjectTemplate, bodyTemplate = sys.RegisterCodeSubjectTemplateEN, sys.RegisterCodeBodyTemplateEN
			} else {
				subjectTemplate, bodyTemplate = sys.RegisterCodeSubjectTemplate, sys.RegisterCodeBodyTemplate
			}
		} else if language == "en" {
			subjectTemplate, bodyTemplate = appdefaults.DefaultRegisterCodeSubjectTemplateEN, appdefaults.DefaultRegisterCodeBodyTemplateEN
		} else {
			subjectTemplate, bodyTemplate = appdefaults.DefaultRegisterCodeSubjectTemplate, appdefaults.DefaultRegisterCodeBodyTemplate
		}
	case "change_email":
		if err == nil && sys != nil {
			if language == "en" {
				subjectTemplate, bodyTemplate = sys.ChangeEmailCodeSubjectTemplateEN, sys.ChangeEmailCodeBodyTemplateEN
			} else {
				subjectTemplate, bodyTemplate = sys.ChangeEmailCodeSubjectTemplate, sys.ChangeEmailCodeBodyTemplate
			}
		} else if language == "en" {
			subjectTemplate, bodyTemplate = appdefaults.DefaultChangeEmailCodeSubjectTemplateEN, appdefaults.DefaultChangeEmailCodeBodyTemplateEN
		} else {
			subjectTemplate, bodyTemplate = appdefaults.DefaultChangeEmailCodeSubjectTemplate, appdefaults.DefaultChangeEmailCodeBodyTemplate
		}
	case "reset_password":
		if err == nil && sys != nil {
			if language == "en" {
				subjectTemplate, bodyTemplate = sys.ResetPasswordCodeSubjectTemplateEN, sys.ResetPasswordCodeBodyTemplateEN
			} else {
				subjectTemplate, bodyTemplate = sys.ResetPasswordCodeSubjectTemplate, sys.ResetPasswordCodeBodyTemplate
			}
		} else if language == "en" {
			subjectTemplate, bodyTemplate = appdefaults.DefaultResetPasswordCodeSubjectTemplateEN, appdefaults.DefaultResetPasswordCodeBodyTemplateEN
		} else {
			subjectTemplate, bodyTemplate = appdefaults.DefaultResetPasswordCodeSubjectTemplate, appdefaults.DefaultResetPasswordCodeBodyTemplate
		}
	case "delete_account":
		if err == nil && sys != nil {
			if language == "en" {
				subjectTemplate, bodyTemplate = sys.DeleteAccountCodeSubjectTemplateEN, sys.DeleteAccountCodeBodyTemplateEN
			} else {
				subjectTemplate, bodyTemplate = sys.DeleteAccountCodeSubjectTemplate, sys.DeleteAccountCodeBodyTemplate
			}
		} else if language == "en" {
			subjectTemplate, bodyTemplate = appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN, appdefaults.DefaultDeleteAccountCodeBodyTemplateEN
		} else {
			subjectTemplate, bodyTemplate = appdefaults.DefaultDeleteAccountCodeSubjectTemplate, appdefaults.DefaultDeleteAccountCodeBodyTemplate
		}
	}

	replacements := map[string]string{
		"{{code}}":    code,
		"{{minutes}}": strconv.Itoa(ttlMinutes),
		"{{email}}":   email,
		"{{country}}": country,
	}
	return templateutil.RenderTemplate(subjectTemplate, replacements), templateutil.RenderTemplate(bodyTemplate, replacements)
}

func (s *SettingsService) BuildMagicLinkEmailContent(email, country, locale, magicLink, requestIP, requestDevice, verifyCode string, ttlMinutes int) (string, string) {
	language := verificationEmailLanguage(country)
	if trimmedLocale := strings.ToLower(strings.TrimSpace(locale)); trimmedLocale != "" {
		if strings.HasPrefix(trimmedLocale, "zh") {
			language = "zh"
		} else {
			language = "en"
		}
	}
	if ttlMinutes <= 0 {
		ttlMinutes = appdefaults.DefaultMagicLinkTTLMinutes
	}

	subjectTemplate := appdefaults.DefaultMagicLinkSubjectTemplate
	bodyTemplate := appdefaults.DefaultMagicLinkBodyTemplate
	if language == "en" {
		subjectTemplate = appdefaults.DefaultMagicLinkSubjectTemplateEN
		bodyTemplate = appdefaults.DefaultMagicLinkBodyTemplateEN
	}
	siteName := appdefaults.DefaultSiteName

	if sys, err := s.GetSystemSettingsReadOnly(); err == nil && sys != nil {
		if language == "en" {
			subjectTemplate = authutilFallbackTemplate(sys.MagicLinkSubjectTemplateEN, appdefaults.DefaultMagicLinkSubjectTemplateEN)
			bodyTemplate = authutilFallbackTemplate(sys.MagicLinkBodyTemplateEN, appdefaults.DefaultMagicLinkBodyTemplateEN)
			if strings.TrimSpace(sys.SiteNameEN) != "" {
				siteName = strings.TrimSpace(sys.SiteNameEN)
			} else if strings.TrimSpace(sys.SiteName) != "" {
				siteName = strings.TrimSpace(sys.SiteName)
			}
		} else {
			subjectTemplate = authutilFallbackTemplate(sys.MagicLinkSubjectTemplate, appdefaults.DefaultMagicLinkSubjectTemplate)
			bodyTemplate = authutilFallbackTemplate(sys.MagicLinkBodyTemplate, appdefaults.DefaultMagicLinkBodyTemplate)
			if strings.TrimSpace(sys.SiteName) != "" {
				siteName = strings.TrimSpace(sys.SiteName)
			}
		}
	}

	replacements := map[string]string{
		"{{magic_link}}":  magicLink,
		"{{minutes}}":     strconv.Itoa(ttlMinutes),
		"{{email}}":       email,
		"{{site_name}}":   siteName,
		"{{ip}}":          strings.TrimSpace(requestIP),
		"{{device}}":      strings.TrimSpace(requestDevice),
		"{{verify_code}}": strings.TrimSpace(verifyCode),
	}
	return templateutil.RenderTemplate(subjectTemplate, replacements), templateutil.RenderTemplate(bodyTemplate, replacements)
}

func authutilFallbackTemplate(raw, fallback string) string {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	return raw
}

func verificationEmailLanguage(country string) string {
	switch strings.ToUpper(strings.TrimSpace(country)) {
	case "CN", "HK", "MO", "TW":
		return "zh"
	default:
		if strings.TrimSpace(country) == "" {
			return "zh"
		}
		return "en"
	}
}
