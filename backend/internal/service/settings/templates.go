package settings

import (
	"fmt"
	"strconv"
	"strings"

	"mysso/backend/internal/appdefaults"
	"mysso/backend/internal/notify"
	"mysso/backend/internal/service/common/authutil"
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
		testConfig := s.deps.Cfg.SMS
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
	template := appdefaults.DefaultSMSRegisterTemplate
	switch strings.ToLower(strings.TrimSpace(purpose)) {
	case "login":
		template = appdefaults.DefaultSMSLoginTemplate
	case "mfa_login":
		template = appdefaults.DefaultSMSLoginTemplate
	case "login_step_up":
		template = appdefaults.DefaultSMSLoginTemplate
	case "login_mfa_enrollment":
		template = appdefaults.DefaultSMSLoginTemplate
	case "reset_password":
		template = appdefaults.DefaultSMSResetPasswordTemplate
	case "change_phone":
		template = appdefaults.DefaultSMSBindPhoneTemplate
	case "verify_current_phone":
		template = appdefaults.DefaultSMSBindPhoneTemplate
	case "risk_phone_binding":
		template = appdefaults.DefaultSMSBindPhoneTemplate
	case "delete_account":
		template = appdefaults.DefaultSMSDeleteAccountTemplate
	}

	if values, err := s.deps.Store.GetSettings("sms_login_template", "sms_register_template", "sms_reset_password_template", "sms_bind_phone_template", "sms_delete_account_template", "sms_signature"); err == nil {
		switch strings.ToLower(strings.TrimSpace(purpose)) {
		case "login":
			template = authutil.FallbackSetting(values["sms_login_template"], appdefaults.DefaultSMSLoginTemplate)
		case "mfa_login":
			template = authutil.FallbackSetting(values["sms_login_template"], appdefaults.DefaultSMSLoginTemplate)
		case "login_step_up":
			template = authutil.FallbackSetting(values["sms_login_template"], appdefaults.DefaultSMSLoginTemplate)
		case "login_mfa_enrollment":
			template = authutil.FallbackSetting(values["sms_login_template"], appdefaults.DefaultSMSLoginTemplate)
		case "reset_password":
			template = authutil.FallbackSetting(values["sms_reset_password_template"], appdefaults.DefaultSMSResetPasswordTemplate)
		case "change_phone":
			template = authutil.FallbackSetting(values["sms_bind_phone_template"], appdefaults.DefaultSMSBindPhoneTemplate)
		case "verify_current_phone":
			template = authutil.FallbackSetting(values["sms_bind_phone_template"], appdefaults.DefaultSMSBindPhoneTemplate)
		case "risk_phone_binding":
			template = authutil.FallbackSetting(values["sms_bind_phone_template"], appdefaults.DefaultSMSBindPhoneTemplate)
		case "delete_account":
			template = authutil.FallbackSetting(values["sms_delete_account_template"], appdefaults.DefaultSMSDeleteAccountTemplate)
		default:
			template = authutil.FallbackSetting(values["sms_register_template"], appdefaults.DefaultSMSRegisterTemplate)
		}
		template = strings.ReplaceAll(template, "{{signature}}", authutil.FallbackSetting(values["sms_signature"], appdefaults.DefaultSMSSignature))
	} else {
		template = strings.ReplaceAll(template, "{{signature}}", strings.TrimSpace(s.deps.Cfg.SMS.Signature))
	}

	template = strings.ReplaceAll(template, "{{code}}", code)
	template = strings.ReplaceAll(template, "{{minutes}}", strconv.Itoa(int(s.deps.Cfg.SMTP.VerificationCodeTTL.Minutes())))
	template = strings.ReplaceAll(template, "{{phone}}", phone)
	return template
}

func (s *SettingsService) BuildVerificationEmailContent(purpose, email, country, code string) (string, string) {
	subjectTemplate := appdefaults.DefaultLoginCodeSubjectTemplate
	bodyTemplate := appdefaults.DefaultLoginCodeBodyTemplate
	language := verificationEmailLanguage(country)

	if purpose == "login" || purpose == "mfa_login" || purpose == "login_step_up" || purpose == "login_mfa_enrollment" {
		if values, err := s.deps.Store.GetSettings("login_code_subject_template", "login_code_body_template", "login_code_subject_template_en", "login_code_body_template_en"); err == nil {
			if language == "en" {
				subjectTemplate = authutil.FallbackSetting(values["login_code_subject_template_en"], appdefaults.DefaultLoginCodeSubjectTemplateEN)
				bodyTemplate = authutil.FallbackSetting(values["login_code_body_template_en"], appdefaults.DefaultLoginCodeBodyTemplateEN)
			} else {
				subjectTemplate = authutil.FallbackSetting(values["login_code_subject_template"], appdefaults.DefaultLoginCodeSubjectTemplate)
				bodyTemplate = authutil.FallbackSetting(values["login_code_body_template"], appdefaults.DefaultLoginCodeBodyTemplate)
			}
		} else {
			if language == "en" {
				subjectTemplate = appdefaults.DefaultLoginCodeSubjectTemplateEN
				bodyTemplate = appdefaults.DefaultLoginCodeBodyTemplateEN
			} else {
				subjectTemplate = appdefaults.DefaultLoginCodeSubjectTemplate
				bodyTemplate = appdefaults.DefaultLoginCodeBodyTemplate
			}
		}
	}

	if purpose == "register" {
		if values, err := s.deps.Store.GetSettings("register_code_subject_template", "register_code_body_template", "register_code_subject_template_en", "register_code_body_template_en"); err == nil {
			if language == "en" {
				subjectTemplate = authutil.FallbackSetting(values["register_code_subject_template_en"], appdefaults.DefaultRegisterCodeSubjectTemplateEN)
				bodyTemplate = authutil.FallbackSetting(values["register_code_body_template_en"], appdefaults.DefaultRegisterCodeBodyTemplateEN)
			} else {
				subjectTemplate = authutil.FallbackSetting(values["register_code_subject_template"], appdefaults.DefaultRegisterCodeSubjectTemplate)
				bodyTemplate = authutil.FallbackSetting(values["register_code_body_template"], appdefaults.DefaultRegisterCodeBodyTemplate)
			}
		} else {
			if language == "en" {
				subjectTemplate = appdefaults.DefaultRegisterCodeSubjectTemplateEN
				bodyTemplate = appdefaults.DefaultRegisterCodeBodyTemplateEN
			} else {
				subjectTemplate = appdefaults.DefaultRegisterCodeSubjectTemplate
				bodyTemplate = appdefaults.DefaultRegisterCodeBodyTemplate
			}
		}
	}
	if purpose == "change_email" {
		if values, err := s.deps.Store.GetSettings("change_email_code_subject_template", "change_email_code_body_template", "change_email_code_subject_template_en", "change_email_code_body_template_en"); err == nil {
			if language == "en" {
				subjectTemplate = authutil.FallbackSetting(values["change_email_code_subject_template_en"], appdefaults.DefaultChangeEmailCodeSubjectTemplateEN)
				bodyTemplate = authutil.FallbackSetting(values["change_email_code_body_template_en"], appdefaults.DefaultChangeEmailCodeBodyTemplateEN)
			} else {
				subjectTemplate = authutil.FallbackSetting(values["change_email_code_subject_template"], appdefaults.DefaultChangeEmailCodeSubjectTemplate)
				bodyTemplate = authutil.FallbackSetting(values["change_email_code_body_template"], appdefaults.DefaultChangeEmailCodeBodyTemplate)
			}
		} else if language == "en" {
			subjectTemplate = appdefaults.DefaultChangeEmailCodeSubjectTemplateEN
			bodyTemplate = appdefaults.DefaultChangeEmailCodeBodyTemplateEN
		} else {
			subjectTemplate = appdefaults.DefaultChangeEmailCodeSubjectTemplate
			bodyTemplate = appdefaults.DefaultChangeEmailCodeBodyTemplate
		}
	}
	if purpose == "reset_password" {
		if values, err := s.deps.Store.GetSettings("reset_password_code_subject_template", "reset_password_code_body_template", "reset_password_code_subject_template_en", "reset_password_code_body_template_en"); err == nil {
			if language == "en" {
				subjectTemplate = authutil.FallbackSetting(values["reset_password_code_subject_template_en"], appdefaults.DefaultResetPasswordCodeSubjectTemplateEN)
				bodyTemplate = authutil.FallbackSetting(values["reset_password_code_body_template_en"], appdefaults.DefaultResetPasswordCodeBodyTemplateEN)
			} else {
				subjectTemplate = authutil.FallbackSetting(values["reset_password_code_subject_template"], appdefaults.DefaultResetPasswordCodeSubjectTemplate)
				bodyTemplate = authutil.FallbackSetting(values["reset_password_code_body_template"], appdefaults.DefaultResetPasswordCodeBodyTemplate)
			}
		} else {
			if language == "en" {
				subjectTemplate = appdefaults.DefaultResetPasswordCodeSubjectTemplateEN
				bodyTemplate = appdefaults.DefaultResetPasswordCodeBodyTemplateEN
			} else {
				subjectTemplate = appdefaults.DefaultResetPasswordCodeSubjectTemplate
				bodyTemplate = appdefaults.DefaultResetPasswordCodeBodyTemplate
			}
		}
	}
	if purpose == "delete_account" {
		if values, err := s.deps.Store.GetSettings("delete_account_code_subject_template", "delete_account_code_body_template", "delete_account_code_subject_template_en", "delete_account_code_body_template_en"); err == nil {
			if language == "en" {
				subjectTemplate = authutil.FallbackSetting(values["delete_account_code_subject_template_en"], appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN)
				bodyTemplate = authutil.FallbackSetting(values["delete_account_code_body_template_en"], appdefaults.DefaultDeleteAccountCodeBodyTemplateEN)
			} else {
				subjectTemplate = authutil.FallbackSetting(values["delete_account_code_subject_template"], appdefaults.DefaultDeleteAccountCodeSubjectTemplate)
				bodyTemplate = authutil.FallbackSetting(values["delete_account_code_body_template"], appdefaults.DefaultDeleteAccountCodeBodyTemplate)
			}
		} else {
			if language == "en" {
				subjectTemplate = appdefaults.DefaultDeleteAccountCodeSubjectTemplateEN
				bodyTemplate = appdefaults.DefaultDeleteAccountCodeBodyTemplateEN
			} else {
				subjectTemplate = appdefaults.DefaultDeleteAccountCodeSubjectTemplate
				bodyTemplate = appdefaults.DefaultDeleteAccountCodeBodyTemplate
			}
		}
	}

	replacements := map[string]string{
		"{{code}}":    code,
		"{{minutes}}": strconv.Itoa(int(s.deps.Cfg.SMTP.VerificationCodeTTL.Minutes())),
		"{{email}}":   email,
		"{{country}}": country,
	}
	return templateutil.RenderTemplate(subjectTemplate, replacements), templateutil.RenderTemplate(bodyTemplate, replacements)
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
