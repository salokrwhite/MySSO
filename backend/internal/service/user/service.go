package user

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/deps"
	"mysso/backend/internal/service/common/templateutil"
	riskservice "mysso/backend/internal/service/risk"
	"mysso/backend/internal/service/settings"
	"strings"
)

type UserService struct {
	deps     *deps.Deps
	audit    *audit.Service
	settings *settings.Service
	risk     *riskservice.Service
}

type Service = UserService

func New(dependencies *deps.Deps, auditService *audit.Service, settingsService *settings.Service) *Service {
	return &UserService{deps: dependencies, audit: auditService, settings: settingsService}
}

func (s *UserService) SetRiskService(risk *riskservice.Service) {
	s.risk = risk
}

func (s *UserService) GetUserAnnouncement(userID string) (bool, string, error) {
	u, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return false, "", err
	}
	return u.AnnouncementEnabled, strings.TrimSpace(u.AnnouncementContent), nil
}

func (s *UserService) UpdateUserPreferredLocale(userID, preferredLocale string) (domain.User, error) {
	preferredLocale = strings.TrimSpace(preferredLocale)
	if preferredLocale == "" {
		return domain.User{}, fmt.Errorf("preferred locale is required")
	}
	if len(preferredLocale) > 16 {
		return domain.User{}, fmt.Errorf("preferred locale is invalid")
	}
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	user.PreferredLocale = preferredLocale
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return domain.User{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_preferred_locale", user.ID, map[string]any{
		"preferred_locale": preferredLocale,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_preferred_locale", user.ID, map[string]any{
		"preferred_locale": preferredLocale,
	})
	return user, nil
}

func (s *UserService) UpdateUserDisplayName(userID, displayName string) (domain.User, error) {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return domain.User{}, fmt.Errorf("display name is required")
	}
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	user.DisplayName = displayName
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return domain.User{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_display_name", user.ID, map[string]any{
		"display_name": displayName,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_display_name", user.ID, map[string]any{
		"display_name": displayName,
	})
	return user, nil
}

func (s *UserService) UpdateUserGender(userID, gender string) (domain.User, error) {
	normalizedGender, err := templateutil.NormalizeGender(gender)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return domain.User{}, err
	}
	user.Gender = normalizedGender
	if err := s.deps.Store.UpdateUser(user); err != nil {
		return domain.User{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", user.ID)
	s.audit.Record(user.ID, user.Role, "user.profile.update_gender", user.ID, map[string]any{
		"gender": normalizedGender,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_gender", user.ID, map[string]any{
		"gender": normalizedGender,
	})
	return user, nil
}

func (s *UserService) GetUserAvatarURL(userID string) (string, error) {
	u, err := s.deps.Store.GetUser(userID)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(u.AvatarURL), nil
}

func (s *UserService) UpdateUserAvatarURL(userID, avatarURL string) error {
	scopedPrefix := "user-avatar-" + appurl.UploadOwnerScopeToken(userID) + "__"
	safeAvatarURL, err := appurl.ValidateSafeImageAssetURLForOwner(avatarURL, scopedPrefix)
	if err != nil {
		return err
	}
	currentAvatarURL, _ := s.GetUserAvatarURL(userID)
	if err := s.deps.Store.UpdateUserAvatar(userID, safeAvatarURL); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_user", userID)
	deletePrefix := scopedPrefix
	if !strings.Contains(currentAvatarURL, "__") {
		deletePrefix = "user-avatar-"
	}
	appurl.RemoveReplacedUploadedFileWithPrefix(currentAvatarURL, safeAvatarURL, deletePrefix)
	s.deps.AppendUserOperationLog(userID, "user.profile.update_avatar", userID, map[string]any{
		"previous_avatar_url": currentAvatarURL,
		"avatar_url":          safeAvatarURL,
	})
	return nil
}
