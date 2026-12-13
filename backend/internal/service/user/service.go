package user

import (
	"fmt"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/service/audit"
	"mysso/backend/internal/service/common/appurl"
	"mysso/backend/internal/service/common/authutil"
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

func (s *UserService) invalidateUserSessionsAndRefreshTokens(userID string) error {
	if err := s.deps.Store.DeleteSessionsByUser(userID); err != nil {
		return err
	}
	if err := s.deps.Store.RevokeRefreshTokensByUser(userID); err != nil {
		return err
	}
	return nil
}

func (s *UserService) GetUserAnnouncement(userID string) (bool, string, error) {
	values, err := s.deps.Store.GetSettings(domain.UserAnnouncementEnabledKey(userID), domain.UserAnnouncementContentKey(userID))
	if err != nil {
		return false, "", err
	}
	enabled := authutil.FallbackBoolSetting(values[domain.UserAnnouncementEnabledKey(userID)], false)
	content := strings.TrimSpace(values[domain.UserAnnouncementContentKey(userID)])
	return enabled, content, nil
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
	s.audit.Record(user.ID, user.Role, "user.profile.update_gender", user.ID, map[string]any{
		"gender": normalizedGender,
	})
	s.deps.AppendUserOperationLog(user.ID, "user.profile.update_gender", user.ID, map[string]any{
		"gender": normalizedGender,
	})
	return user, nil
}

func (s *UserService) GetUserAvatarURL(userID string) (string, error) {
	values, err := s.deps.Store.GetSettings(templateutil.UserAvatarSettingKey(userID))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(values[templateutil.UserAvatarSettingKey(userID)]), nil
}

func (s *UserService) UpdateUserAvatarURL(userID, avatarURL string) error {
	settingKey := templateutil.UserAvatarSettingKey(userID)
	values, err := s.deps.Store.GetSettings(settingKey)
	if err != nil {
		return err
	}
	currentAvatarURL := strings.TrimSpace(values[settingKey])
	avatarURL = strings.TrimSpace(avatarURL)
	if err := s.deps.Store.UpsertSettings(map[string]string{settingKey: avatarURL}); err != nil {
		return err
	}
	appurl.RemoveReplacedUploadedFile(currentAvatarURL, avatarURL)
	s.deps.AppendUserOperationLog(userID, "user.profile.update_avatar", userID, map[string]any{
		"previous_avatar_url": currentAvatarURL,
		"avatar_url":          avatarURL,
	})
	return nil
}
