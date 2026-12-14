package install

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mysso/backend/internal/config"
	storemysql "mysso/backend/internal/store/mysql"
)

var ErrAlreadyInstalled = errors.New("system already installed")

type Status struct {
	Installed           bool   `json:"installed"`
	ConfiguredDB        bool   `json:"configured_db"`
	Step                string `json:"step"`
	DefaultPublicBase   string `json:"default_public_base_url"`
	DefaultIssuer       string `json:"default_issuer"`
	DefaultFrontendBase string `json:"default_frontend_base_url"`
}

type CompleteRequest struct {
	DB               config.DBConfig `json:"db"`
	PublicBaseURL    string          `json:"public_base_url"`
	FrontendBaseURL  string          `json:"frontend_base_url"`
	Issuer           string          `json:"issuer"`
	AdminEmail       string          `json:"admin_email"`
	AdminDisplayName string          `json:"admin_display_name"`
	AdminPassword    string          `json:"admin_password"`
}

type Service struct {
	cfg config.Config
}

func NewService(cfg config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) Status() Status {
	if !s.cfg.DB.IsConfigured() {
		return Status{Installed: false, ConfiguredDB: false, Step: "database", DefaultPublicBase: s.cfg.HTTP.PublicBase, DefaultIssuer: s.cfg.OIDC.Issuer, DefaultFrontendBase: s.cfg.HTTP.FrontendBase}
	}
	db, err := openDB(s.cfg.DB)
	if err != nil {
		return Status{Installed: false, ConfiguredDB: true, Step: "database", DefaultPublicBase: s.cfg.HTTP.PublicBase, DefaultIssuer: s.cfg.OIDC.Issuer, DefaultFrontendBase: s.cfg.HTTP.FrontendBase}
	}
	defer db.Close()
	installed, err := isInstalled(db)
	if err != nil {
		return Status{Installed: false, ConfiguredDB: true, Step: "migrate", DefaultPublicBase: s.cfg.HTTP.PublicBase, DefaultIssuer: s.cfg.OIDC.Issuer, DefaultFrontendBase: s.cfg.HTTP.FrontendBase}
	}
	if installed {
		return Status{Installed: true, ConfiguredDB: true, Step: "complete", DefaultPublicBase: s.cfg.HTTP.PublicBase, DefaultIssuer: s.cfg.OIDC.Issuer, DefaultFrontendBase: s.cfg.HTTP.FrontendBase}
	}
	return Status{Installed: false, ConfiguredDB: true, Step: "admin", DefaultPublicBase: s.cfg.HTTP.PublicBase, DefaultIssuer: s.cfg.OIDC.Issuer, DefaultFrontendBase: s.cfg.HTTP.FrontendBase}
}

func (s *Service) ValidateDB(dbCfg config.DBConfig) error {
	if err := s.validateInstallDBTarget(dbCfg); err != nil {
		return err
	}
	db, err := openDB(dbCfg)
	if err != nil {
		return err
	}
	defer db.Close()
	return nil
}

func (s *Service) Complete(req CompleteRequest) (config.Config, error) {
	if err := s.validateInstallDBTarget(req.DB); err != nil {
		return config.Config{}, err
	}
	if strings.ContainsAny(req.PublicBaseURL+req.FrontendBaseURL+req.Issuer, "\r\n\x00") {
		return config.Config{}, fmt.Errorf("invalid control character in installation urls")
	}
	db, err := openDB(req.DB)
	if err != nil {
		return config.Config{}, err
	}
	defer db.Close()

	installed, err := isInstalled(db)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return config.Config{}, err
	}
	if installed {
		return config.Config{}, ErrAlreadyInstalled
	}
	if err := runInitialMigration(db); err != nil {
		return config.Config{}, err
	}
	installed, err = isInstalled(db)
	if err == nil && installed {
		return config.Config{}, ErrAlreadyInstalled
	}
	runtimeCfg, err := buildInstallRuntimeConfig(s.cfg, req)
	if err != nil {
		return config.Config{}, err
	}
	runtimeCfg.Install.Enabled = false
	if err := ensureSigningKeyMaterial(&runtimeCfg); err != nil {
		return config.Config{}, err
	}
	if err := seedInitialData(db, req, runtimeCfg); err != nil {
		return config.Config{}, err
	}
	if err := writeEnvFile(req, runtimeCfg); err != nil {
		return config.Config{}, err
	}
	return runtimeCfg, nil
}

func openDB(dbCfg config.DBConfig) (*sql.DB, error) {
	if !dbCfg.IsConfigured() {
		return nil, fmt.Errorf("database config incomplete")
	}
	return storemysql.Open(dbCfg)
}

func isInstalled(db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'system_settings'
	`).Scan(&count)
	if err != nil {
		return false, err
	}
	if count == 0 {
		return false, nil
	}
	var value string
	err = db.QueryRow(`SELECT setting_value FROM system_settings WHERE setting_key = 'installed'`).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return value == "true", nil
}

func runInitialMigration(db *sql.DB) error {
	migrationPath := filepath.Join("migrations", "001_init.sql")
	// #nosec G304 -- fixed repository migration path, not user-controlled input.
	content, err := os.ReadFile(migrationPath)
	if err != nil {
		return err
	}
	for _, stmt := range splitSQLStatements(string(content)) {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("run migration %s: %w", filepath.Base(migrationPath), err)
		}
	}
	return nil
}
