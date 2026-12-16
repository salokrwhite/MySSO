package http

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/service"
	"mysso/backend/internal/service/common/appurl"
)

func (s *Server) handleSendProfileSMSCode(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	var req smsCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "sms_code",
		Purpose: req.Purpose,
		Target:  req.Phone,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, err := s.services.User.SendPhoneVerificationCode(user.ID, req.Phone, req.Purpose)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds})
}

func (s *Server) handleMe(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	sess, _ := c.Get("session")
	activeOrgID := ""
	if typedSess, ok := sess.(domain.Session); ok {
		activeOrgID = typedSess.ActiveOrgID
	}
	avatarURL := strings.TrimSpace(user.AvatarURL)
	announcementEnabled := user.AnnouncementEnabled
	announcementContent := strings.TrimSpace(user.AnnouncementContent)
	identities, platformPerms, orgSummaries := s.services.Org.BuildUserIdentities(user)
	pendingInvitations, _ := s.services.Org.ListPendingInvitationsForUser(user.Email)
	_, _, unreadCount, _ := s.services.User.ListNotifications(user.ID, 1, 1)
	c.JSON(http.StatusOK, gin.H{
		"user":                      buildUserResponse(user, avatarURL, announcementEnabled, announcementContent),
		"active_org_id":             activeOrgID,
		"platform_permissions":      platformPerms,
		"organizations":             orgSummaries,
		"identities":                identities,
		"unread_notification_count": unreadCount,
		"pending_invitation_count":  len(pendingInvitations),
	})
}

func (s *Server) handleMeSecurity(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	c.JSON(http.StatusOK, gin.H{
		"user": buildUserResponse(user, strings.TrimSpace(user.AvatarURL), user.AnnouncementEnabled, strings.TrimSpace(user.AnnouncementContent)),
	})
}

func (s *Server) handleMeProfile(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	c.JSON(http.StatusOK, gin.H{
		"user": buildUserResponse(user, strings.TrimSpace(user.AvatarURL), user.AnnouncementEnabled, strings.TrimSpace(user.AnnouncementContent)),
	})
}

func (s *Server) handleMePrivacy(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	c.JSON(http.StatusOK, gin.H{
		"user": buildUserResponse(user, strings.TrimSpace(user.AvatarURL), user.AnnouncementEnabled, strings.TrimSpace(user.AnnouncementContent)),
	})
}

func (s *Server) handleMeOrganizations(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	_, _, orgSummaries := s.services.Org.BuildUserIdentities(user)
	pendingInvitations, _ := s.services.Org.ListPendingInvitationsForUser(user.Email)
	if pendingInvitations == nil {
		pendingInvitations = []domain.OrgInvitation{}
	}
	c.JSON(http.StatusOK, gin.H{
		"can_create_org":           s.services.Org.CanUserCreateOrganization(user),
		"org_creation_application": user.OrgCreationApplication,
		"organizations":            orgSummaries,
		"pending_invitations":      pendingInvitations,
	})
}

func (s *Server) handleListNotifications(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	page, pageSize := parsePageParams(c, 20)
	items, total, unread, err := s.services.User.ListNotifications(user.ID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if items == nil {
		items = []domain.UserNotification{}
	}
	resp := gin.H{
		"items":        items,
		"total":        total,
		"unread_count": unread,
		"page":         page,
		"page_size":    pageSize,
	}
	if page == 1 {
		pendingInvitations, _ := s.services.Org.ListPendingInvitationsForUser(user.Email)
		if pendingInvitations == nil {
			pendingInvitations = []domain.OrgInvitation{}
		}
		resp["pending_invitations"] = pendingInvitations
		resp["org_creation_application"] = user.OrgCreationApplication
	}
	c.JSON(http.StatusOK, resp)
}

func (s *Server) handleMarkNotificationsRead(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	var req struct {
		IDs []string `json:"ids"`
	}
	_ = c.ShouldBindJSON(&req)
	if err := s.services.User.MarkNotificationsRead(user.ID, req.IDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.notifyUser(user.ID, NotificationEvent{
		Type: "notification_state_updated",
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleDeleteNotification(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "notification id is required"})
		return
	}
	if err := s.services.User.DeleteNotification(user.ID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.notifyUser(user.ID, NotificationEvent{
		Type: "notification_state_updated",
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleClearReadNotifications(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deleted, err := s.services.User.ClearReadNotifications(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.notifyUser(user.ID, NotificationEvent{
		Type: "notification_state_updated",
	})
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleListPasskeys(c *gin.Context) {
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	user := c.MustGet("user").(domain.User)
	items, err := s.services.Passkey.ListPasskeys(user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handlePreparePasskeyRegistration(c *gin.Context) {
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req passkeyRegisterOptionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := s.services.Passkey.PrepareRegistration(user.ID, req.CurrentPassword, req.CurrentMFACode, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleCompletePasskeyRegistration(c *gin.Context) {
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	sessionToken := ""
	if sessVal, ok := c.Get("session"); ok {
		if sess, ok := sessVal.(domain.Session); ok {
			sessionToken = strings.TrimSpace(sess.Token)
		}
	}
	var req passkeyRegisterVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := s.services.Passkey.CompleteRegistration(user.ID, req.ChallengeToken, req.Credential, req.Name, req.CurrentPassword, req.CurrentMFACode, c.ClientIP(), deviceID, sessionToken)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": item})
}

func (s *Server) handleDeletePasskey(c *gin.Context) {
	if !s.services.Settings.IsPasskeyLoginEnabled() {
		c.JSON(http.StatusForbidden, gin.H{"error": "passkey login is disabled"})
		return
	}
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req deletePasskeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Passkey.DeletePasskey(user.ID, c.Param("id"), req.CurrentPassword, req.CurrentMFACode, c.ClientIP(), deviceID); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleUpdateProfile(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	sessionToken := ""
	if sessVal, ok := c.Get("session"); ok {
		if sess, ok := sessVal.(domain.Session); ok {
			sessionToken = strings.TrimSpace(sess.Token)
		}
	}
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedUser := user
	authInvalidated := false
	var err error
	if strings.TrimSpace(req.DisplayName) != "" {
		updatedUser, err = s.services.User.UpdateUserDisplayName(updatedUser.ID, req.DisplayName)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if req.Gender != nil {
		updatedUser, err = s.services.User.UpdateUserGender(updatedUser.ID, *req.Gender)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if strings.TrimSpace(req.Email) != "" {
		updatedUser, err = s.services.User.UpdateUserEmail(updatedUser.ID, req.Email, req.Code, req.CurrentPassword, c.ClientIP(), deviceID, req.CurrentMFACode)
		if err != nil {
			if writeSecurityFlowError(c, err) {
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		authInvalidated = true
	}
	if strings.TrimSpace(req.Phone) != "" {
		hadPhone := strings.TrimSpace(updatedUser.Phone) != ""
		updatedUser, err = s.services.User.UpdateUserPhoneWithSession(updatedUser.ID, req.Phone, req.Code, req.CurrentPhoneCode, req.CurrentPassword, c.ClientIP(), deviceID, req.CurrentMFACode, sessionToken)
		if err != nil {
			if writeSecurityFlowError(c, err) {
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if hadPhone {
			authInvalidated = true
		}
	}
	if req.PreferredLocale != nil {
		updatedUser, err = s.services.User.UpdateUserPreferredLocale(updatedUser.ID, *req.PreferredLocale)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if strings.TrimSpace(req.DisplayName) == "" &&
		req.Gender == nil &&
		strings.TrimSpace(req.Email) == "" &&
		strings.TrimSpace(req.Phone) == "" &&
		req.PreferredLocale == nil &&
		strings.TrimSpace(req.Code) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no profile changes provided"})
		return
	}
	if authInvalidated {
		s.clearSessionCookie(c)
	}
	c.JSON(http.StatusOK, gin.H{
		"user":             buildUserResponse(updatedUser, strings.TrimSpace(updatedUser.AvatarURL), updatedUser.AnnouncementEnabled, strings.TrimSpace(updatedUser.AnnouncementContent)),
		"relogin_required": authInvalidated,
	})
}

func (s *Server) handleUpdateMFA(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	sessionToken := ""
	if sessVal, ok := c.Get("session"); ok {
		if sess, ok := sessVal.(domain.Session); ok {
			sessionToken = strings.TrimSpace(sess.Token)
		}
	}
	var req updateMFARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedUser, recoveryCodes, err := s.services.User.UpdateUserMFAWithTOTP(
		user.ID,
		req.Enabled,
		req.Method,
		req.CurrentPassword,
		req.CurrentMFACode,
		req.TargetMFACode,
		req.TOTPSetupToken,
		c.ClientIP(),
		deviceID,
		sessionToken,
	)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reloginRequired := !req.Enabled
	if reloginRequired {
		s.clearSessionCookie(c)
	}
	resp := gin.H{
		"user":             buildUserResponse(updatedUser, strings.TrimSpace(updatedUser.AvatarURL), updatedUser.AnnouncementEnabled, strings.TrimSpace(updatedUser.AnnouncementContent)),
		"relogin_required": reloginRequired,
	}
	if len(recoveryCodes) > 0 {
		resp["recovery_codes"] = recoveryCodes
	}
	c.JSON(http.StatusOK, resp)
}

func (s *Server) handleBeginTOTPSetup(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req beginTOTPSetupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	payload, err := s.services.User.BeginTOTPSetup(user.ID, req.CurrentPassword, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payload})
}

func (s *Server) handleRegenerateTOTPRecoveryCodes(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req regenerateTOTPRecoveryCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedUser, codes, err := s.services.User.RegenerateTOTPRecoveryCodes(user.ID, req.CurrentPassword, req.CurrentMFACode, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":           buildUserResponse(updatedUser, strings.TrimSpace(updatedUser.AvatarURL), updatedUser.AnnouncementEnabled, strings.TrimSpace(updatedUser.AnnouncementContent)),
		"recovery_codes": codes,
	})
}

func (s *Server) handleSendCurrentMFACode(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req currentMFACodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !s.requireCaptchaForCodeSend(c, captchaContext{
		Flow:    "current_mfa",
		Purpose: "mfa_login",
		Target:  user.ID,
	}, captchaProof{
		Ticket:    req.CaptchaTicket,
		Answer:    req.Captcha,
		Challenge: req.CaptchaChallenge,
		Sign:      req.CaptchaSign,
	}) {
		return
	}
	cooldownSeconds, method, err := s.services.User.SendCurrentMFACode(user.ID, req.CurrentPassword, c.ClientIP(), deviceID, req.Method)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
				"method":              method,
			})
			return
		}
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds, "method": method})
}

func (s *Server) handleUploadUserAvatar(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "user_avatar_upload:"+user.ID, 15, 10*time.Minute) {
		return
	}
	prefix := "user-avatar-" + appurl.UploadOwnerScopeToken(user.ID) + "__"
	avatarURL, err := s.storeUploadedImage(c, "file", "avatars", prefix)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing avatar file"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	targetPath := strings.TrimPrefix(avatarURL, "/")
	if err := s.services.User.UpdateUserAvatarURL(user.ID, avatarURL); err != nil {
		_ = os.Remove(targetPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: avatarURL}})
}

func (s *Server) handleDeleteUserAvatar(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if err := s.services.User.UpdateUserAvatarURL(user.ID, ""); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uploadSiteLogoResponse{URL: ""}})
}

func (s *Server) handleUpdatePassword(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req updatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.User.UpdateUserPassword(user.ID, req.CurrentPassword, req.NewPassword, c.ClientIP(), deviceID, req.CurrentMFACode); err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

func (s *Server) handleRequestAccountDeletion(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req requestAccountDeletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedUser, err := s.services.User.RequestUserDeletion(user.ID, req.CurrentPassword, req.EmailCode, req.PhoneCode, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{
		"scheduled":             true,
		"deletion_requested_at": updatedUser.DeletionRequestedAt,
		"deletion_scheduled_at": updatedUser.DeletionScheduledAt,
		"grace_period_days":     7,
	})
}

func (s *Server) handleExportUserData(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	sessionVal, _ := c.Get("session")
	session, _ := sessionVal.(domain.Session)
	deviceID := s.ensureDeviceIDCookie(c)
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		MFACode         string `json:"mfa_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	content, fileName, err := s.services.User.ExportUserDataCSVWithMFA(user.ID, req.CurrentPassword, req.MFACode, session.ACR, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.QueryEscape(fileName))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

func (s *Server) handleConsents(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	c.JSON(http.StatusOK, gin.H{"items": s.services.Consent.ListConsents(user.ID)})
}

func (s *Server) handleRevokeConsent(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if err := s.services.Consent.RevokeConsent(user.ID, c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK)
}

func (s *Server) handleBatchRevokeConsents(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	var req batchConsentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Consent.BatchRevokeConsents(user.ID, req.ConsentIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func (s *Server) handleUserDeletionCheck(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	res, err := s.services.User.CheckUserDeletion(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleLeaveOrganization(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	orgID := strings.TrimSpace(c.Param("orgId"))
	if orgID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "organization id is required"})
		return
	}
	if err := s.services.Org.LeaveOrganization(orgID, user.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgID, user.ID, "org.member.leave", "member", user.ID, map[string]any{
		"email": user.Email,
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleSendCurrentEmailVerificationCode(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "me_email_verify_send:"+user.ID, 5, 10*time.Minute) {
		return
	}
	cooldownSeconds, err := s.services.User.SendCurrentEmailVerificationCode(user.ID)
	if err != nil {
		var cooldownErr *service.VerificationCooldownError
		if errors.As(err, &cooldownErr) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               err.Error(),
				"retry_after_seconds": cooldownErr.RetryAfterSeconds,
				"cooldown_seconds":    cooldownSeconds,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true, "cooldown_seconds": cooldownSeconds})
}

func (s *Server) handleConfirmCurrentEmailVerification(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	deviceID := s.ensureDeviceIDCookie(c)
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := s.services.User.ConfirmCurrentEmailVerification(user.ID, req.Code, c.ClientIP(), deviceID)
	if err != nil {
		if writeSecurityFlowError(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":   true,
		"user": buildUserResponse(updated, strings.TrimSpace(updated.AvatarURL), updated.AnnouncementEnabled, strings.TrimSpace(updated.AnnouncementContent)),
	})
}
