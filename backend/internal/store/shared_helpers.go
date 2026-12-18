package store

import (
	"encoding/json"
	"strings"
	"time"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/security"
)

const (
	AuthChallengeTypeMFA                 = "mfa_login"
	AuthChallengeTypeDeletionLogin       = "deletion_login"
	AuthChallengeTypePasskeyRegistration = "passkey_registration"
	AuthChallengeTypePasskeyLogin        = "passkey_login"
	AuthChallengeTypePhoneBinding        = "phone_binding"
	AuthChallengeTypeLoginStepUp         = "login_step_up"
	AuthChallengeTypeLoginMFAEnrollment  = "login_mfa_enrollment"
	AuthChallengeTypeLoginPasswordChange = "login_password_change"
	AuthChallengeTypeQRLogin             = "qr_login"
)

func NormalizeAppClientSecret(secret string) (string, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" || security.LooksLikeBcryptHash(secret) {
		return secret, nil
	}
	return security.HashPassword(secret)
}

func NormalizeAuditLog(log domain.AuditLog) domain.AuditLog {
	if strings.TrimSpace(log.Category) == "" {
		log.Category = domain.AuditLogCategoryAudit
	}
	if strings.TrimSpace(log.Scope) == "" {
		if log.Category == domain.AuditLogCategoryUserOperation || strings.TrimSpace(log.SubjectUserID) != "" {
			log.Scope = domain.AuditLogScopeUser
		} else {
			log.Scope = domain.AuditLogScopePlatform
		}
	}
	log.SubjectUserID = strings.TrimSpace(log.SubjectUserID)
	return log
}

func UserOperationToAuditLog(log domain.UserOperationLog) domain.AuditLog {
	return NormalizeAuditLog(domain.AuditLog{
		ID:            log.ID,
		Category:      domain.AuditLogCategoryUserOperation,
		Scope:         domain.AuditLogScopeUser,
		ActorID:       log.UserID,
		ActorRole:     domain.RoleUser,
		SubjectUserID: log.UserID,
		Action:        log.Action,
		TargetID:      log.TargetID,
		Detail:        log.Detail,
		CreatedAt:     log.CreatedAt,
	})
}

func MarshalAuthChallengePayload(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func UnmarshalAuthChallengePayload[T any](payload string) (T, error) {
	var value T
	if strings.TrimSpace(payload) == "" {
		return value, nil
	}
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		return value, err
	}
	return value, nil
}

type RiskTargetOrgChallengePayload struct {
	RiskClientJSON string `json:"risk_client_json,omitempty"`
	TargetOrgID    string `json:"target_org_id,omitempty"`
}

type DeletionLoginChallengePayload struct {
	DeletionScheduledAt time.Time `json:"deletion_scheduled_at"`
	RiskClientJSON      string    `json:"risk_client_json,omitempty"`
	TargetOrgID         string    `json:"target_org_id,omitempty"`
}

type LoginStepUpChallengePayload struct {
	EffectiveMode  string `json:"effective_mode"`
	EmailTarget    string `json:"email_target"`
	PhoneTarget    string `json:"phone_target"`
	RiskClientJSON string `json:"risk_client_json,omitempty"`
	TargetOrgID    string `json:"target_org_id,omitempty"`
}

type LoginMFAEnrollmentChallengePayload struct {
	ClientIP            string `json:"client_ip,omitempty"`
	RiskClientJSON      string `json:"risk_client_json,omitempty"`
	RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
	RiskAssessed        bool   `json:"risk_assessed,omitempty"`
	TargetOrgID         string `json:"target_org_id,omitempty"`
}

type LoginPasswordChangeChallengePayload struct {
	TargetOrgID         string `json:"target_org_id,omitempty"`
	ForceOrgMFA         bool   `json:"force_org_mfa,omitempty"`
	Reason              string `json:"reason,omitempty"`
	PasswordAgeDays     int    `json:"password_age_days,omitempty"`
	MaxAgeDays          int    `json:"max_age_days,omitempty"`
	ClientIP            string `json:"client_ip,omitempty"`
	RiskClientJSON      string `json:"risk_client_json,omitempty"`
	RiskStepUpSatisfied bool   `json:"risk_step_up_satisfied,omitempty"`
	RiskAssessed        bool   `json:"risk_assessed,omitempty"`
}

type QRLoginChallengePayload struct {
	UserEmail       string `json:"user_email,omitempty"`
	UserDisplayName string `json:"user_display_name,omitempty"`
	UserRole        string `json:"user_role,omitempty"`
	SessionToken    string `json:"session_token,omitempty"`
	FlowResultJSON  string `json:"flow_result_json,omitempty"`
	PollNonce       string `json:"poll_nonce,omitempty"`
	IP              string `json:"ip,omitempty"`
	UserAgent       string `json:"user_agent,omitempty"`
	DeviceKeyID     string `json:"device_key_id,omitempty"`
	DevicePublicKey string `json:"device_public_key,omitempty"`
	Fingerprint     string `json:"fingerprint,omitempty"`
}

func EncodeMFALoginChallenge(challenge domain.MFALoginChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(RiskTargetOrgChallengePayload{
		RiskClientJSON: challenge.RiskClientJSON,
		TargetOrgID:    challenge.TargetOrgID,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypeMFA,
		UserID:        challenge.UserID,
		Channel:       challenge.Method,
		Target:        challenge.Target,
		ACR:           challenge.PrimaryACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodeMFALoginChallenge(item domain.AuthChallenge) (domain.MFALoginChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[RiskTargetOrgChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.MFALoginChallenge{}, err
	}
	return domain.MFALoginChallenge{
		Token:          item.Token,
		UserID:         item.UserID,
		TargetOrgID:    payload.TargetOrgID,
		PrimaryACR:     item.ACR,
		Method:         item.Channel,
		Target:         item.Target,
		RiskClientJSON: payload.RiskClientJSON,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func EncodeDeletionLoginChallenge(challenge domain.DeletionLoginChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(DeletionLoginChallengePayload{
		DeletionScheduledAt: challenge.DeletionScheduledAt,
		RiskClientJSON:      challenge.RiskClientJSON,
		TargetOrgID:         challenge.TargetOrgID,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypeDeletionLogin,
		UserID:        challenge.UserID,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodeDeletionLoginChallenge(item domain.AuthChallenge) (domain.DeletionLoginChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[DeletionLoginChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.DeletionLoginChallenge{}, err
	}
	return domain.DeletionLoginChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		ACR:                 item.ACR,
		RiskClientJSON:      payload.RiskClientJSON,
		DeletionScheduledAt: payload.DeletionScheduledAt,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func EncodePhoneBindingChallenge(challenge domain.PhoneBindingChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(RiskTargetOrgChallengePayload{
		RiskClientJSON: challenge.RiskClientJSON,
		TargetOrgID:    challenge.TargetOrgID,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypePhoneBinding,
		UserID:        challenge.UserID,
		Target:        challenge.Reason,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodePhoneBindingChallenge(item domain.AuthChallenge) (domain.PhoneBindingChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[RiskTargetOrgChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.PhoneBindingChallenge{}, err
	}
	return domain.PhoneBindingChallenge{
		Token:          item.Token,
		UserID:         item.UserID,
		TargetOrgID:    payload.TargetOrgID,
		Reason:         item.Target,
		ACR:            item.ACR,
		RiskClientJSON: payload.RiskClientJSON,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func EncodeLoginStepUpChallenge(challenge domain.LoginStepUpChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(LoginStepUpChallengePayload{
		EffectiveMode:  string(challenge.EffectiveMode),
		EmailTarget:    challenge.EmailTarget,
		PhoneTarget:    challenge.PhoneTarget,
		RiskClientJSON: challenge.RiskClientJSON,
		TargetOrgID:    challenge.TargetOrgID,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypeLoginStepUp,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodeLoginStepUpChallenge(item domain.AuthChallenge) (domain.LoginStepUpChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[LoginStepUpChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.LoginStepUpChallenge{}, err
	}
	effectiveMode := domain.LoginStepUpMode(payload.EffectiveMode)
	if effectiveMode == "" {
		effectiveMode = domain.LoginStepUpModeNone
	}
	return domain.LoginStepUpChallenge{
		Token:          item.Token,
		UserID:         item.UserID,
		TargetOrgID:    payload.TargetOrgID,
		LoginMethod:    item.Channel,
		ACR:            item.ACR,
		EffectiveMode:  effectiveMode,
		EmailTarget:    payload.EmailTarget,
		PhoneTarget:    payload.PhoneTarget,
		RiskClientJSON: payload.RiskClientJSON,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}, nil
}

func EncodeLoginMFAEnrollmentChallenge(challenge domain.LoginMFAEnrollmentChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(LoginMFAEnrollmentChallengePayload{
		ClientIP:            challenge.ClientIP,
		RiskClientJSON:      challenge.RiskClientJSON,
		RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
		RiskAssessed:        challenge.RiskAssessed,
		TargetOrgID:         challenge.TargetOrgID,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypeLoginMFAEnrollment,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodeLoginMFAEnrollmentChallenge(item domain.AuthChallenge) (domain.LoginMFAEnrollmentChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[LoginMFAEnrollmentChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.LoginMFAEnrollmentChallenge{}, err
	}
	return domain.LoginMFAEnrollmentChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		LoginMethod:         item.Channel,
		ACR:                 item.ACR,
		ClientIP:            payload.ClientIP,
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
		RiskAssessed:        payload.RiskAssessed,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func EncodeLoginPasswordChangeChallenge(challenge domain.LoginPasswordChangeChallenge) (domain.AuthChallenge, error) {
	payload, err := MarshalAuthChallengePayload(LoginPasswordChangeChallengePayload{
		TargetOrgID:         challenge.TargetOrgID,
		ForceOrgMFA:         challenge.ForceOrgMFA,
		Reason:              challenge.Reason,
		PasswordAgeDays:     challenge.PasswordAgeDays,
		MaxAgeDays:          challenge.MaxAgeDays,
		ClientIP:            challenge.ClientIP,
		RiskClientJSON:      challenge.RiskClientJSON,
		RiskStepUpSatisfied: challenge.RiskStepUpSatisfied,
		RiskAssessed:        challenge.RiskAssessed,
	})
	if err != nil {
		return domain.AuthChallenge{}, err
	}
	return domain.AuthChallenge{
		Token:         challenge.Token,
		ChallengeType: AuthChallengeTypeLoginPasswordChange,
		UserID:        challenge.UserID,
		Channel:       challenge.LoginMethod,
		ACR:           challenge.ACR,
		PayloadJSON:   payload,
		ExpiresAt:     challenge.ExpiresAt,
		CreatedAt:     challenge.CreatedAt,
	}, nil
}

func DecodeLoginPasswordChangeChallenge(item domain.AuthChallenge) (domain.LoginPasswordChangeChallenge, error) {
	payload, err := UnmarshalAuthChallengePayload[LoginPasswordChangeChallengePayload](item.PayloadJSON)
	if err != nil {
		return domain.LoginPasswordChangeChallenge{}, err
	}
	return domain.LoginPasswordChangeChallenge{
		Token:               item.Token,
		UserID:              item.UserID,
		TargetOrgID:         payload.TargetOrgID,
		ForceOrgMFA:         payload.ForceOrgMFA,
		LoginMethod:         item.Channel,
		ACR:                 item.ACR,
		Reason:              payload.Reason,
		PasswordAgeDays:     payload.PasswordAgeDays,
		MaxAgeDays:          payload.MaxAgeDays,
		ClientIP:            payload.ClientIP,
		RiskClientJSON:      payload.RiskClientJSON,
		RiskStepUpSatisfied: payload.RiskStepUpSatisfied,
		RiskAssessed:        payload.RiskAssessed,
		ExpiresAt:           item.ExpiresAt,
		CreatedAt:           item.CreatedAt,
	}, nil
}

func QRLoginPayloadJSON(challenge domain.QRLoginChallenge) (string, error) {
	payload := QRLoginChallengePayload{
		UserEmail:       challenge.UserEmail,
		UserDisplayName: challenge.UserDisplayName,
		UserRole:        string(challenge.UserRole),
		SessionToken:    challenge.SessionToken,
		FlowResultJSON:  challenge.FlowResultJSON,
		PollNonce:       challenge.PollNonce,
		IP:              challenge.IP,
		UserAgent:       challenge.UserAgent,
		DeviceKeyID:     challenge.DeviceKeyID,
		DevicePublicKey: challenge.DevicePublicKey,
		Fingerprint:     challenge.Fingerprint,
	}
	data, err := json.Marshal(payload) // #nosec G117 -- intentionally persists short-lived QR session token for polling completion.
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ApplyQRLoginPayload(challenge *domain.QRLoginChallenge, payloadJSON string) {
	if challenge == nil || strings.TrimSpace(payloadJSON) == "" {
		return
	}
	var payload QRLoginChallengePayload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return
	}
	challenge.UserEmail = payload.UserEmail
	challenge.UserDisplayName = payload.UserDisplayName
	challenge.UserRole = domain.Role(payload.UserRole)
	challenge.SessionToken = payload.SessionToken
	challenge.FlowResultJSON = payload.FlowResultJSON
	challenge.PollNonce = payload.PollNonce
	challenge.IP = payload.IP
	challenge.UserAgent = payload.UserAgent
	challenge.DeviceKeyID = payload.DeviceKeyID
	challenge.DevicePublicKey = payload.DevicePublicKey
	challenge.Fingerprint = payload.Fingerprint
}

func AuthChallengeToQRLoginChallenge(item domain.AuthChallenge) domain.QRLoginChallenge {
	challenge := domain.QRLoginChallenge{
		ChallengeToken: item.Token,
		ScanToken:      item.LookupToken,
		Status:         domain.QRLoginStatus(item.Status),
		UserID:         item.UserID,
		ExpiresAt:      item.ExpiresAt,
		CreatedAt:      item.CreatedAt,
	}
	if item.UpdatedAt != nil {
		challenge.UpdatedAt = *item.UpdatedAt
	}
	ApplyQRLoginPayload(&challenge, item.PayloadJSON)
	return challenge
}
