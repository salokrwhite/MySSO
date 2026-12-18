CREATE TABLE IF NOT EXISTS `audit_logs` (
  `id` varchar(64) NOT NULL,
  `category` varchar(32) NOT NULL DEFAULT 'audit',
  `scope` varchar(32) NOT NULL DEFAULT 'platform',
  `actor_id` varchar(64) NOT NULL,
  `actor_role` varchar(32) NOT NULL,
  `subject_user_id` varchar(64) NOT NULL DEFAULT '',
  `action` varchar(128) NOT NULL,
  `target_id` varchar(64) NOT NULL,
  `detail_json` json DEFAULT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_audit_logs_created_at` (`created_at`),
  KEY `idx_audit_logs_category_created` (`category`,`created_at`),
  KEY `idx_audit_logs_subject_created` (`subject_user_id`,`created_at`),
  KEY `idx_audit_logs_action_created` (`action`,`created_at`),
  KEY `idx_audit_logs_target_created` (`target_id`,`created_at`),
  KEY `idx_audit_logs_actor_created` (`actor_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `authorization_codes` (
  `code` varchar(128) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `client_id` varchar(128) NOT NULL,
  `redirect_uri` varchar(512) NOT NULL,
  `scopes` text NOT NULL,
  `code_challenge` varchar(255) DEFAULT '',
  `code_challenge_method` varchar(32) DEFAULT '',
  `nonce` varchar(255) DEFAULT '',
  `state` varchar(255) DEFAULT '',
  `auth_time` datetime DEFAULT NULL,
  `acr` varchar(255) NOT NULL DEFAULT '',
  `expires_at` datetime NOT NULL,
  `used` tinyint(1) NOT NULL DEFAULT '0',
  PRIMARY KEY (`code`),
  KEY `idx_authorization_codes_cleanup` (`expires_at`,`used`),
  KEY `idx_authorization_codes_user_id` (`user_id`),
  KEY `idx_authorization_codes_client_id` (`client_id`),
  KEY `idx_authorization_codes_org_id` (`org_id`),
  KEY `idx_authorization_codes_used` (`used`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `client_apps` (
  `id` varchar(64) NOT NULL,
  `owner_user_id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `name` varchar(255) NOT NULL,
  `icon_url` varchar(255) NOT NULL DEFAULT '',
  `client_id` varchar(128) NOT NULL,
  `client_secret` varchar(255) NOT NULL,
  `description` text,
  `frontchannel_logout_uri` varchar(255) NOT NULL DEFAULT '',
  `allow_get_session_logout` tinyint(1) NOT NULL DEFAULT '0',
  `redirect_uris_json` text,
  `post_logout_redirect_uris_json` text,
  `scopes_json` text,
  `grant_types_json` text,
  `allowed_audiences_json` text,
  `status` varchar(32) NOT NULL,
  `access_scope` varchar(32) NOT NULL DEFAULT 'all_users',
  `access_epoch` int(11) NOT NULL DEFAULT '1',
  `review_comment` varchar(255) DEFAULT '',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `client_id` (`client_id`),
  KEY `idx_client_apps_owner_user_id` (`owner_user_id`),
  KEY `idx_client_apps_org_id` (`org_id`),
  KEY `idx_client_apps_status` (`status`),
  KEY `idx_client_apps_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `consents` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `client_id` varchar(128) NOT NULL,
  `scopes` text NOT NULL,
  `created_at` datetime NOT NULL,
  `revoked_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_consents_user_revoked_created_at` (`user_id`,`revoked_at`,`created_at`),
  KEY `idx_consents_client_created_at` (`client_id`,`created_at`),
  KEY `idx_consents_client_revoked_user_created` (`client_id`,`revoked_at`,`user_id`,`created_at`),
  KEY `idx_consents_revoked_at` (`revoked_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `auth_challenges` (
  `token` varchar(64) NOT NULL,
  `challenge_type` varchar(64) NOT NULL,
  `lookup_token` varchar(128) DEFAULT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'pending',
  `user_id` varchar(64) NOT NULL DEFAULT '',
  `channel` varchar(32) NOT NULL DEFAULT '',
  `target` varchar(255) NOT NULL DEFAULT '',
  `acr` varchar(255) NOT NULL DEFAULT '',
  `payload_json` json DEFAULT NULL,
  `expires_at` datetime NOT NULL,
  `consumed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  PRIMARY KEY (`token`),
  UNIQUE KEY `uniq_auth_challenges_type_lookup_token` (`challenge_type`,`lookup_token`),
  KEY `idx_auth_challenges_type_expires` (`challenge_type`,`expires_at`),
  KEY `idx_auth_challenges_type_status_expires` (`challenge_type`,`status`,`expires_at`),
  KEY `idx_auth_challenges_type_user` (`challenge_type`,`user_id`),
  KEY `idx_auth_challenges_user_id` (`user_id`),
  KEY `idx_auth_challenges_type_created` (`challenge_type`,`created_at`),
  KEY `idx_auth_challenges_consumed_at` (`consumed_at`),
  KEY `idx_auth_challenges_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_groups` (
  `id` varchar(64) NOT NULL,
  `owner_user_id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `tenant_scope_key` varchar(128) GENERATED ALWAYS AS (if((`org_id` = ''),concat('user:',`owner_user_id`),concat('org:',`org_id`))) STORED,
  `name` varchar(128) NOT NULL,
  `description` varchar(500) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_org_groups_tenant_name` (`tenant_scope_key`,`name`),
  KEY `idx_developer_groups_owner_user_id` (`owner_user_id`),
  KEY `idx_developer_groups_org_id` (`org_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_group_members` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `group_id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_developer_group_member` (`group_id`,`user_id`),
  KEY `idx_developer_group_members_user_group` (`user_id`,`group_id`),
  KEY `idx_org_group_members_group_created` (`group_id`,`created_at`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_group_bindings` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_id` varchar(64) NOT NULL,
  `group_id` varchar(64) NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_app_group_binding` (`app_id`,`group_id`),
  KEY `idx_app_group_bindings_group_id` (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_user_access_states` (
  `app_id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `access_version` int(11) NOT NULL DEFAULT '1',
  `ban_id` varchar(64) NOT NULL DEFAULT '',
  `ban_reason` varchar(500) NOT NULL DEFAULT '',
  `ban_expires_at` datetime DEFAULT NULL,
  `ban_created_at` datetime DEFAULT NULL,
  `ban_updated_at` datetime DEFAULT NULL,
  `acl_effect` varchar(16) NOT NULL DEFAULT '',
  `acl_reason` varchar(500) NOT NULL DEFAULT '',
  `acl_expires_at` datetime DEFAULT NULL,
  `acl_updated_by` varchar(64) NOT NULL DEFAULT '',
  `acl_updated_at` datetime DEFAULT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`app_id`,`user_id`),
  KEY `idx_app_user_access_states_user_app_ban` (`user_id`,`app_id`,`ban_id`,`ban_expires_at`),
  KEY `idx_app_user_access_states_app_ban_updated_at` (`app_id`,`ban_updated_at`),
  KEY `idx_app_user_access_states_ban_expires_at` (`ban_expires_at`),
  KEY `idx_app_user_access_states_app_acl` (`app_id`,`acl_effect`,`acl_expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_audit_logs` (
  `id` varchar(64) NOT NULL,
  `owner_user_id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `actor_id` varchar(64) NOT NULL,
  `action` varchar(128) NOT NULL,
  `target_type` varchar(64) NOT NULL DEFAULT '',
  `target_id` varchar(64) NOT NULL DEFAULT '',
  `app_id` varchar(64) NOT NULL DEFAULT '',
  `user_id` varchar(64) NOT NULL DEFAULT '',
  `group_id` varchar(64) NOT NULL DEFAULT '',
  `detail_json` json DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_developer_access_logs_owner_created_at` (`owner_user_id`,`created_at`),
  KEY `idx_developer_access_logs_org_created_at` (`org_id`,`created_at`),
  KEY `idx_org_audit_logs_created_at` (`created_at`),
  KEY `idx_org_audit_logs_deleted_created` (`deleted_at`,`created_at`),
  KEY `idx_org_audit_logs_org_deleted_created` (`org_id`,`deleted_at`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `send_logs` (
  `id` varchar(64) NOT NULL,
  `channel` varchar(32) NOT NULL,
  `target` varchar(255) NOT NULL,
  `content` text NOT NULL,
  `account_email` varchar(255) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_send_logs_channel_created_at` (`channel`,`created_at`),
  KEY `idx_send_logs_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `verification_codes` (
  `id` varchar(64) NOT NULL,
  `channel` varchar(32) NOT NULL,
  `target` varchar(255) NOT NULL,
  `country` varchar(64) NOT NULL DEFAULT '',
  `purpose` varchar(32) NOT NULL,
  `code` varchar(16) NOT NULL,
  `failed_attempts` int(11) NOT NULL DEFAULT '0',
  `expires_at` datetime NOT NULL,
  `consumed` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_verification_lookup` (`channel`,`target`,`purpose`,`code`,`consumed`,`expires_at`),
  KEY `idx_verification_latest` (`channel`,`target`,`purpose`,`created_at`),
  KEY `idx_verification_channel_target_created` (`channel`,`target`,`created_at`),
  KEY `idx_verification_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `verification_daily_quotas` (
  `channel` varchar(16) NOT NULL,
  `target` varchar(191) NOT NULL,
  `day_date` char(10) NOT NULL,
  `send_count` int(11) NOT NULL DEFAULT '0',
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`channel`,`target`,`day_date`),
  KEY `idx_verification_daily_quotas_day` (`day_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `gateway_policies` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `name` varchar(255) NOT NULL,
  `path` varchar(255) NOT NULL,
  `method` varchar(16) NOT NULL,
  `scopes` text NOT NULL,
  `claims` text NOT NULL,
  `required_audience` varchar(255) NOT NULL DEFAULT '',
  `allowed_token_types` varchar(32) NOT NULL DEFAULT 'any',
  `required_app_permissions_json` text,
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `description` text,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_gateway_policies_org_enabled` (`org_id`,`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `api_resources` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `identifier` varchar(255) NOT NULL,
  `name` varchar(255) NOT NULL,
  `description` text,
  `scopes_json` text,
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_api_resources_identifier` (`identifier`),
  KEY `idx_api_resources_org_id` (`org_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_resource_delegations` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL,
  `resource_type` varchar(32) NOT NULL,
  `resource_id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `permission_level` varchar(16) NOT NULL DEFAULT 'manage',
  `created_by` varchar(64) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_org_res_delegation` (`org_id`,`resource_type`,`resource_id`,`user_id`),
  KEY `idx_org_res_delegation_user` (`org_id`,`user_id`,`resource_type`),
  KEY `idx_org_res_delegation_res` (`org_id`,`resource_type`,`resource_id`),
  KEY `idx_org_res_delegation_res_only` (`resource_type`,`resource_id`),
  KEY `idx_org_res_delegation_user_only` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_resources` (
  `id` varchar(64) NOT NULL,
  `app_id` varchar(64) NOT NULL,
  `parent_id` varchar(64) NOT NULL DEFAULT '',
  `code` varchar(128) NOT NULL,
  `name` varchar(128) NOT NULL,
  `type` varchar(24) NOT NULL DEFAULT 'menu',
  `http_method` varchar(16) NOT NULL DEFAULT '',
  `path` varchar(255) NOT NULL DEFAULT '',
  `sort_order` int(11) NOT NULL DEFAULT '0',
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `description` varchar(500) NOT NULL DEFAULT '',
  `meta_json` text,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_resources_app_code` (`app_id`,`code`),
  KEY `idx_app_resources_app_parent` (`app_id`,`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_roles` (
  `id` varchar(64) NOT NULL,
  `app_id` varchar(64) NOT NULL,
  `code` varchar(128) NOT NULL,
  `name` varchar(128) NOT NULL,
  `description` varchar(500) NOT NULL DEFAULT '',
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_roles_app_code` (`app_id`,`code`),
  KEY `idx_app_roles_app_id` (`app_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_role_resources` (
  `role_id` varchar(64) NOT NULL,
  `resource_id` varchar(64) NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`role_id`,`resource_id`),
  KEY `idx_app_role_resources_res` (`resource_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `app_role_bindings` (
  `id` varchar(64) NOT NULL,
  `app_id` varchar(64) NOT NULL,
  `role_id` varchar(64) NOT NULL,
  `subject_type` varchar(24) NOT NULL,
  `subject_id` varchar(64) NOT NULL,
  `include_sub_departments` tinyint(1) NOT NULL DEFAULT '1',
  `created_by` varchar(64) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_role_binding` (`app_id`,`role_id`,`subject_type`,`subject_id`),
  KEY `idx_app_role_bindings_app_subject` (`app_id`,`subject_type`,`subject_id`),
  KEY `idx_app_role_bindings_role` (`role_id`),
  KEY `idx_app_role_bindings_subject` (`subject_type`,`subject_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `passkeys` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `name` varchar(255) NOT NULL,
  `credential_id` varchar(512) NOT NULL,
  `credential_json` json NOT NULL,
  `sign_count` int(10) unsigned NOT NULL DEFAULT '0',
  `aaguid` varchar(64) NOT NULL DEFAULT '',
  `transports_json` json DEFAULT NULL,
  `last_used_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_passkeys_credential_id` (`credential_id`),
  KEY `idx_passkeys_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `refresh_tokens` (
  `token` varchar(255) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `client_id` varchar(128) NOT NULL,
  `scopes` text NOT NULL,
  `auth_time` datetime DEFAULT NULL,
  `acr` varchar(255) NOT NULL DEFAULT '',
  `rotated_from_token` varchar(255) NOT NULL DEFAULT '',
  `replaced_by_token` varchar(255) NOT NULL DEFAULT '',
  `created_at` datetime DEFAULT NULL,
  `expires_at` datetime NOT NULL,
  `revoked` tinyint(1) NOT NULL DEFAULT '0',
  `revoked_at` datetime DEFAULT NULL,
  PRIMARY KEY (`token`),
  KEY `idx_refresh_tokens_expires_at` (`expires_at`),
  KEY `idx_refresh_tokens_user_client_revoked` (`user_id`,`client_id`,`revoked`),
  KEY `idx_refresh_tokens_client_revoked` (`client_id`,`revoked`),
  KEY `idx_refresh_tokens_org_revoked` (`org_id`,`revoked`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `scope_definitions` (
  `scope_key` varchar(128) NOT NULL,
  `display_name` varchar(128) NOT NULL,
  `description` text NOT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `developer_selectable` tinyint(1) NOT NULL DEFAULT '1',
  `is_system` tinyint(1) NOT NULL DEFAULT '0',
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`scope_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `sessions` (
  `token` varchar(255) NOT NULL,
  `session_id` varchar(64) NOT NULL DEFAULT '',
  `user_id` varchar(64) NOT NULL,
  `role` varchar(32) NOT NULL,
  `active_org_id` varchar(64) NOT NULL DEFAULT '',
  `authenticated_at` datetime DEFAULT NULL,
  `last_seen_at` datetime DEFAULT NULL,
  `ip_address` varchar(64) NOT NULL DEFAULT '',
  `user_agent` varchar(512) NOT NULL DEFAULT '',
  `client_type` varchar(32) NOT NULL DEFAULT '',
  `acr` varchar(255) NOT NULL DEFAULT '',
  `device_key_id` varchar(128) NOT NULL DEFAULT '',
  `device_public_key` text,
  `expires_at` datetime NOT NULL,
  PRIMARY KEY (`token`),
  KEY `idx_sessions_session_id` (`session_id`),
  KEY `idx_sessions_user_id` (`user_id`),
  KEY `idx_sessions_expires_at` (`expires_at`),
  KEY `idx_sessions_last_seen_at` (`last_seen_at`),
  KEY `idx_sessions_active_org_id` (`active_org_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `system_settings` (
  `setting_key` varchar(191) NOT NULL,
  `setting_value` text NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`setting_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `risk_events` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL DEFAULT '',
  `event_type` varchar(64) NOT NULL,
  `identifier_hash` varchar(128) NOT NULL DEFAULT '',
  `failure_reason` varchar(128) NOT NULL DEFAULT '',
  `risk_score` int NOT NULL DEFAULT '0',
  `risk_level` varchar(32) NOT NULL DEFAULT 'low',
  `action_taken` varchar(32) NOT NULL DEFAULT 'logged',
  `ip_address` varchar(64) NOT NULL DEFAULT '',
  `ip_country` varchar(64) NOT NULL DEFAULT '',
  `ip_region` varchar(128) NOT NULL DEFAULT '',
  `ip_city` varchar(128) NOT NULL DEFAULT '',
  `device_fingerprint` varchar(128) NOT NULL DEFAULT '',
  `device_key_id` varchar(128) NOT NULL DEFAULT '',
  `client_type` varchar(32) NOT NULL DEFAULT '',
  `user_agent` text,
  `signals_json` json DEFAULT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_risk_events_user_created_at` (`user_id`,`created_at`),
  KEY `idx_risk_events_type_created_at` (`event_type`,`created_at`),
  KEY `idx_risk_events_identifier_created_at` (`identifier_hash`,`created_at`),
  KEY `idx_risk_events_ip_created_at` (`ip_address`,`created_at`),
  KEY `idx_risk_events_level_created_at` (`risk_level`,`created_at`),
  KEY `idx_risk_events_created_at` (`created_at`),
  KEY `idx_risk_events_ip_type_created` (`ip_address`,`event_type`,`created_at`),
  KEY `idx_risk_events_ident_type_created` (`identifier_hash`,`event_type`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `device_profiles` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `device_fingerprint` varchar(128) NOT NULL,
  `device_key_id` varchar(128) NOT NULL DEFAULT '',
  `client_type` varchar(32) NOT NULL DEFAULT '',
  `first_ip` varchar(64) NOT NULL DEFAULT '',
  `last_ip` varchar(64) NOT NULL DEFAULT '',
  `first_seen_at` datetime NOT NULL,
  `last_seen_at` datetime NOT NULL,
  `last_risk_score` int NOT NULL DEFAULT '0',
  `last_risk_level` varchar(32) NOT NULL DEFAULT 'low',
  `blocked_at` datetime DEFAULT NULL,
  `trusted_until` datetime DEFAULT NULL,
  `mitigated_until` datetime DEFAULT NULL,
  `profile_reset_at` datetime DEFAULT NULL,
  `trust_reason` varchar(500) NOT NULL DEFAULT '',
  `trust_updated_by` varchar(64) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_device_profiles_user_fingerprint` (`user_id`,`device_fingerprint`),
  KEY `idx_device_profiles_user_last_seen` (`user_id`,`last_seen_at`),
  KEY `idx_device_profiles_trusted_until` (`trusted_until`),
  KEY `idx_device_profiles_mitigated_until` (`mitigated_until`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `login_history` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `ip_address` varchar(64) NOT NULL DEFAULT '',
  `ip_country` varchar(64) NOT NULL DEFAULT '',
  `ip_region` varchar(128) NOT NULL DEFAULT '',
  `ip_city` varchar(128) NOT NULL DEFAULT '',
  `device_fingerprint` varchar(128) NOT NULL DEFAULT '',
  `device_key_id` varchar(128) NOT NULL DEFAULT '',
  `client_type` varchar(32) NOT NULL DEFAULT '',
  `risk_score` int NOT NULL DEFAULT '0',
  `risk_level` varchar(32) NOT NULL DEFAULT 'low',
  `success` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_login_history_user_created_at` (`user_id`,`created_at`),
  KEY `idx_login_history_user_success_created` (`user_id`,`success`,`created_at`),
  KEY `idx_login_history_success_created` (`success`,`created_at`),
  KEY `idx_login_history_ip_created_at` (`ip_address`,`created_at`),
  KEY `idx_login_history_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `ip_blacklist` (
  `id` varchar(64) NOT NULL,
  `ip_address` varchar(64) NOT NULL,
  `reason` varchar(500) NOT NULL DEFAULT '',
  `created_by` varchar(64) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  `expires_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_ip_blacklist_ip` (`ip_address`),
  KEY `idx_ip_blacklist_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `users` (
  `id` varchar(64) NOT NULL,
  `country` varchar(64) NOT NULL DEFAULT '',
  `gender` varchar(16) NOT NULL DEFAULT '',
  `preferred_locale` varchar(16) NOT NULL DEFAULT '',
  `email` varchar(255) NOT NULL,
  `email_verified` tinyint(1) NOT NULL DEFAULT '1',
  `phone` varchar(32) DEFAULT '',
  `display_name` varchar(255) NOT NULL,
  `avatar_url` varchar(512) NOT NULL DEFAULT '',
  `password_hash` varchar(255) NOT NULL,
  `role` varchar(32) NOT NULL,
  `account_type` varchar(32) NOT NULL DEFAULT 'personal',
  `home_org_id` varchar(64) NOT NULL DEFAULT '',
  `can_create_org` tinyint(1) NOT NULL DEFAULT '0',
  `org_creation_status` varchar(32) NOT NULL DEFAULT '',
  `org_creation_application_json` text,
  `status` varchar(32) NOT NULL,
  `freeze_reason` varchar(500) NOT NULL DEFAULT '',
  `freeze_source` varchar(32) NOT NULL DEFAULT '',
  `mfa_enabled` tinyint(1) NOT NULL DEFAULT '0',
  `mfa_method` varchar(32) NOT NULL DEFAULT '',
  `mfa_secret` varchar(255) DEFAULT '',
  `mfa_recovery_codes_json` text,
  `totp_last_step` bigint(20) NOT NULL DEFAULT '0',
  `security_policy_json` text,
  `announcement_enabled` tinyint(1) NOT NULL DEFAULT '0',
  `announcement_content` text,
  `auth_version` int(11) NOT NULL DEFAULT '1',
  `password_changed_at` datetime DEFAULT NULL,
  `last_login_at` datetime DEFAULT NULL,
  `last_device_ip` varchar(64) DEFAULT '',
  `deletion_requested_at` datetime DEFAULT NULL,
  `deletion_scheduled_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`),
  KEY `idx_users_phone` (`phone`),
  KEY `idx_users_role` (`role`),
  KEY `idx_users_home_org_id` (`home_org_id`),
  KEY `idx_users_status_del_created` (`status`,`deletion_scheduled_at`,`created_at`),
  KEY `idx_users_org_creation_status` (`org_creation_status`,`updated_at`),
  KEY `idx_users_created_at` (`created_at`),
  KEY `idx_users_deletion_scheduled_at` (`deletion_scheduled_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


INSERT IGNORE INTO `scope_definitions` (`scope_key`, `display_name`, `description`, `enabled`, `developer_selectable`, `is_system`, `updated_at`) VALUES
('country', '国家/地区资料', '允许读取账号注册的国家/地区。', 1, 1, 1, NOW()),
('email', '邮箱资料', '允许读取账号邮箱地址。', 1, 1, 1, NOW()),
('gateway.read', '网关受保护资源读取', '允许访问系统里受 scope 保护的网关或 API 资源。', 1, 1, 1, NOW()),
('groups', 'Organization Groups', 'Access user''s custom group memberships in the active organization', 1, 1, 1, NOW()),
('openid', '基础登录', '确认用户身份并建立 OIDC 登录会话。', 1, 1, 1, NOW()),
('org', 'Organization Info', 'Access active organization ID, slug, and name', 1, 1, 1, NOW()),
('phone', '手机号资料', '允许读取账号绑定手机号。', 1, 1, 1, NOW()),
('profile', '公开资料', '允许读取昵称、头像等公开资料。', 1, 1, 1, NOW()),
('role', '账号角色信息', '允许读取账号当前角色标识，例如 user、developer、admin。', 1, 1, 1, NOW()),
('roles', 'Organization Roles', 'Access user''s assigned roles in the active organization', 1, 1, 1, NOW());

INSERT INTO system_settings (setting_key, setting_value, updated_at)
VALUES
    ('login_code_subject_template_en', 'MySSO Login Verification Code', NOW()),
    ('login_code_body_template_en', 'Hello,\n\nYour login verification code is {{code}}. It is valid for {{minutes}} minutes.\n\nEmail: {{email}}\n\nIf this was not you, please ignore this email.', NOW()),
    ('register_code_subject_template_en', 'MySSO Registration Verification Code', NOW()),
    ('register_code_body_template_en', 'Hello,\n\nYour registration verification code is {{code}}. It is valid for {{minutes}} minutes.\n\nEmail: {{email}}\nCountry/Region: {{country}}\n\nIf this was not you, please ignore this email.', NOW()),
    ('reset_password_code_subject_template_en', 'MySSO Password Reset Verification Code', NOW()),
    ('reset_password_code_body_template_en', 'Hello,\n\nYou are resetting the password for your MySSO account by email verification code. Your code is {{code}} and it is valid for {{minutes}} minutes.\n\nEmail: {{email}}\n\nIf this was not you, please ignore this email.', NOW()),
    ('delete_account_code_subject_template_en', 'MySSO Account Deletion Verification Code', NOW()),
    ('delete_account_code_body_template_en', 'Hello,\n\nYou are requesting deletion of your MySSO account. Your verification code is {{code}} and it is valid for {{minutes}} minutes.\n\nAccount email: {{email}}\n\nIf this was not you, please review your account security immediately.', NOW()),
    ('change_email_code_subject_template', 'MySSO 邮箱变更验证码', NOW()),
    ('change_email_code_body_template', '你好，\n\n你正在修改 MySSO 账号绑定邮箱，验证码是 {{code}} ，{{minutes}} 分钟内有效。\n\n新邮箱：{{email}}\n\n如果这不是你的操作，请忽略此邮件。', NOW()),
    ('change_email_code_subject_template_en', 'MySSO Email Change Verification Code', NOW()),
    ('change_email_code_body_template_en', 'Hello,\n\nYou are changing the email address bound to your MySSO account. Your verification code is {{code}} and it is valid for {{minutes}} minutes.\n\nNew email: {{email}}\n\nIf this was not you, please ignore this email.', NOW()),
    ('magic_link_subject_template', '[{{site_name}}] 批准魔法链接登录请求', NOW()),
    ('magic_link_body_template', '你好，\n\n你正在申请通过魔法链接登录 {{site_name}}。请核对以下信息后点击下方链接批准原页面登录（{{minutes}} 分钟内单次有效）：\n\n登录账号：{{email}}\n发起 IP：{{ip}}\n发起设备：{{device}}\n本次登录核对码：{{verify_code}}\n\n{{magic_link}}\n\n如果这不是你的本人操作，请勿批准或直接在页面中拒绝本次登录，你的账号依然安全。', NOW()),
    ('magic_link_subject_template_en', '[{{site_name}}] Approve Magic Link Sign-In', NOW()),
    ('magic_link_body_template_en', 'Hello,\n\nYou requested to sign in to {{site_name}} using a magic link. Verify the details below and click the link to approve sign-in on your original browser (valid once for {{minutes}} minutes):\n\nAccount email: {{email}}\nRequesting IP: {{ip}}\nRequesting device: {{device}}\nVerification code: {{verify_code}}\n\n{{magic_link}}\n\nIf you did not request this, do not approve it (or click Reject on the page). Your account remains safe.', NOW()),
    ('enable_magic_link_login', 'true', NOW()),
    ('magic_link_ttl_minutes', '10', NOW()),
    ('enable_totp_mfa', 'true', NOW()),
    ('email_verification_code_daily_limit', '0', NOW()),
    ('sms_verification_code_daily_limit', '0', NOW()),
    ('developer_managed_users_search_window_seconds', '10', NOW()),
    ('developer_managed_users_search_limit', '5', NOW()),
    ('captcha_image_rate_limit_per_minute', '60', NOW()),
    ('captcha_precheck_rate_limit_per_minute', '120', NOW()),
    ('captcha_target_rate_limit_per_minute', '20', NOW()),
    ('risk_medium_threshold', '30', NOW()),
    ('risk_high_threshold', '60', NOW()),
    ('risk_critical_threshold', '80', NOW()),
    ('risk_auto_block_threshold', '90', NOW()),
    ('risk_max_failed_logins', '5', NOW()),
    ('risk_lockout_minutes', '15', NOW()),
    ('risk_enable_geo_check', 'true', NOW()),
    ('risk_enable_device_check', 'true', NOW()),
    ('risk_enable_behavior_check', 'true', NOW()),
    ('risk_enable_ip_blacklist', 'true', NOW()),
    ('risk_enable_mitigation', 'true', NOW()),
    ('risk_allow_block_step_up', 'true', NOW()),
    ('risk_trusted_device_days', '30', NOW()),
    ('risk_mitigation_hours', '72', NOW()),
    ('risk_trusted_ips', '[]', NOW()),
    ('risk_high_risk_countries', '[]', NOW())
ON DUPLICATE KEY UPDATE
    setting_value = VALUES(setting_value),
    updated_at = VALUES(updated_at);

CREATE TABLE IF NOT EXISTS `organizations` (
  `id` varchar(64) NOT NULL,
  `slug` varchar(128) NOT NULL,
  `name` varchar(255) NOT NULL,
  `logo_url` varchar(512) NOT NULL DEFAULT '',
  `description` text,
  `org_type` varchar(32) NOT NULL DEFAULT 'enterprise',
  `status` varchar(32) NOT NULL DEFAULT 'active',
  `owner_user_id` varchar(64) NOT NULL DEFAULT '',
  `settings_json` json DEFAULT NULL,
  `deletion_requested_at` datetime DEFAULT NULL,
  `deletion_scheduled_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_organizations_slug` (`slug`),
  KEY `idx_organizations_owner_user_id` (`owner_user_id`),
  KEY `idx_organizations_status` (`status`),
  KEY `idx_organizations_deletion_scheduled_at` (`deletion_scheduled_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_members` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'active',
  `employee_no` varchar(128) NOT NULL DEFAULT '',
  `title` varchar(128) NOT NULL DEFAULT '',
  `joined_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_org_member` (`org_id`,`user_id`),
  KEY `idx_org_members_user_id` (`user_id`),
  KEY `idx_org_members_org_joined` (`org_id`,`joined_at`),
  KEY `idx_org_members_org_status_joined` (`org_id`,`status`,`joined_at`),
  KEY `idx_org_members_org_empno` (`org_id`,`employee_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_invitations` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL,
  `email` varchar(255) NOT NULL,
  `inviter_user_id` varchar(64) NOT NULL DEFAULT '',
  `role_id` varchar(64) NOT NULL DEFAULT '',
  `department_id` varchar(64) NOT NULL DEFAULT '',
  `token` varchar(128) NOT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'pending',
  `expires_at` datetime NOT NULL,
  `accepted_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_org_invitation_token` (`token`),
  KEY `idx_org_invitations_org_status` (`org_id`,`status`),
  KEY `idx_org_invitations_org_created` (`org_id`,`created_at`),
  KEY `idx_org_invitations_role_status` (`role_id`,`status`),
  KEY `idx_org_invitations_email_status` (`email`,`status`),
  KEY `idx_org_invitations_status_expires` (`status`,`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_departments` (
  `id` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL,
  `parent_id` varchar(64) NOT NULL DEFAULT '',
  `path` varchar(1024) NOT NULL DEFAULT '',
  `name` varchar(255) NOT NULL,
  `sort_order` int(11) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_org_departments_org_parent` (`org_id`,`parent_id`),
  KEY `idx_org_departments_org_path` (`org_id`,`path`(255))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_member_departments` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `org_id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `department_id` varchar(64) NOT NULL,
  `is_primary` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_org_member_dept` (`org_id`,`user_id`,`department_id`),
  KEY `idx_org_member_dept_user_only` (`user_id`),
  KEY `idx_org_member_dept_org_dept_user` (`org_id`,`department_id`,`user_id`),
  KEY `idx_org_member_dept_dept` (`department_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `roles` (
  `id` varchar(64) NOT NULL,
  `scope` varchar(32) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `code` varchar(128) NOT NULL,
  `name` varchar(128) NOT NULL,
  `description` varchar(500) NOT NULL DEFAULT '',
  `is_builtin` tinyint(1) NOT NULL DEFAULT '0',
  `data_scope` varchar(32) NOT NULL DEFAULT 'all',
  `permissions_json` text,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_roles_scope_org_code` (`scope`,`org_id`,`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `role_bindings` (
  `id` varchar(64) NOT NULL,
  `scope` varchar(32) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `subject_type` varchar(32) NOT NULL,
  `subject_id` varchar(64) NOT NULL,
  `role_id` varchar(64) NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_role_binding` (`scope`,`org_id`,`subject_type`,`subject_id`,`role_id`),
  KEY `idx_role_bindings_subject_global` (`subject_type`,`subject_id`),
  KEY `idx_role_bindings_scope_org_created` (`scope`,`org_id`,`created_at`),
  KEY `idx_role_bindings_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `user_notifications` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `category` varchar(32) NOT NULL DEFAULT 'system',
  `type` varchar(64) NOT NULL,
  `org_id` varchar(64) NOT NULL DEFAULT '',
  `org_name` varchar(255) NOT NULL DEFAULT '',
  `title` varchar(255) NOT NULL DEFAULT '',
  `body` text,
  `payload_json` text,
  `read_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `is_deleted` tinyint(1) GENERATED ALWAYS AS (`deleted_at` IS NOT NULL) VIRTUAL,
  `is_read` tinyint(1) GENERATED ALWAYS AS (`read_at` IS NOT NULL) VIRTUAL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_notif_inbox` (`user_id`,`deleted_at`,`created_at`),
  KEY `idx_user_notif_unread` (`user_id`,`deleted_at`,`read_at`),
  KEY `idx_user_notif_type_created` (`type`,`created_at`),
  KEY `idx_user_notif_state_created` (`is_deleted`,`is_read`,`created_at`,`id`),
  KEY `idx_user_notif_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `org_email_domains` (
  `domain` varchar(191) NOT NULL,
  `org_id` varchar(64) NOT NULL,
  `verification_token` varchar(128) NOT NULL,
  `status` varchar(32) NOT NULL DEFAULT 'pending',
  `verified_domain` varchar(191) DEFAULT NULL,
  `verified_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`org_id`,`domain`),
  UNIQUE KEY `uniq_org_email_domains_verified` (`verified_domain`),
  KEY `idx_org_email_domains_domain` (`domain`),
  KEY `idx_org_email_domains_org_status` (`org_id`,`status`),
  KEY `idx_org_email_domains_status_created` (`status`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `user_risk_summaries` (
  `user_id` varchar(64) NOT NULL,
  `event_count` int NOT NULL DEFAULT '0',
  `login_success_count` int NOT NULL DEFAULT '0',
  `failed_login_count` int NOT NULL DEFAULT '0',
  `blocked_count` int NOT NULL DEFAULT '0',
  `step_up_count` int NOT NULL DEFAULT '0',
  `captcha_count` int NOT NULL DEFAULT '0',
  `max_risk_score` int NOT NULL DEFAULT '0',
  `comprehensive_score` int NOT NULL DEFAULT '0',
  `last_risk_score` int NOT NULL DEFAULT '0',
  `last_risk_level` varchar(32) NOT NULL DEFAULT 'low',
  `last_event_type` varchar(64) NOT NULL DEFAULT '',
  `last_action_taken` varchar(32) NOT NULL DEFAULT '',
  `last_ip` varchar(64) NOT NULL DEFAULT '',
  `last_ip_country` varchar(64) NOT NULL DEFAULT '',
  `last_ip_region` varchar(128) NOT NULL DEFAULT '',
  `last_ip_city` varchar(128) NOT NULL DEFAULT '',
  `last_client_type` varchar(32) NOT NULL DEFAULT '',
  `last_event_at` datetime DEFAULT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`user_id`),
  KEY `idx_user_risk_summaries_score` (`max_risk_score`,`last_event_at`),
  KEY `idx_user_risk_summaries_event_score` (`last_event_at`,`comprehensive_score`),
  KEY `idx_user_risk_summaries_level_score` (`last_risk_level`,`max_risk_score`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `magic_link_challenges` (
  `id` varchar(64) NOT NULL,
  `token_hash` char(64) NOT NULL,
  `poll_token_hash` char(64) NOT NULL DEFAULT '',
  `user_id` varchar(64) NOT NULL,
  `email` varchar(255) NOT NULL,
  `target_org_id` varchar(64) NOT NULL DEFAULT '',
  `oidc_query` text NOT NULL,
  `request_ip` varchar(64) NOT NULL DEFAULT '',
  `request_device_id` varchar(128) NOT NULL DEFAULT '',
  `request_ua` varchar(128) NOT NULL DEFAULT '',
  `verify_code` varchar(8) NOT NULL DEFAULT '',
  `status` varchar(16) NOT NULL DEFAULT 'pending',
  `approved_at` datetime DEFAULT NULL,
  `approved_ip` varchar(64) NOT NULL DEFAULT '',
  `expires_at` datetime NOT NULL,
  `consumed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_magic_link_token_hash` (`token_hash`),
  KEY `idx_magic_link_poll_token_hash` (`poll_token_hash`),
  KEY `idx_magic_link_email_created` (`email`,`created_at`),
  KEY `idx_magic_link_user_id` (`user_id`),
  KEY `idx_magic_link_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `user_password_histories` (
  `id` varchar(64) NOT NULL,
  `user_id` varchar(64) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `created_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_uph_user_created` (`user_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
