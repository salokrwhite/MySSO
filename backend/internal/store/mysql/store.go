package mysql

import (
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"mysso/backend/internal/config"
	"mysso/backend/internal/store"
)

type CleanupPlan = store.CleanupPlan

var (
	ErrNotFound                         = store.ErrNotFound
	ErrPasskeyCredentialExists          = store.ErrPasskeyCredentialExists
	ErrAuthorizationCodeUnavailable     = store.ErrAuthorizationCodeUnavailable
	ErrAuthorizationCodeRequestMismatch = store.ErrAuthorizationCodeRequestMismatch
	ErrAuthorizationCodePKCEMismatch    = store.ErrAuthorizationCodePKCEMismatch
	ErrRefreshTokenClientMismatch       = store.ErrRefreshTokenClientMismatch
	ErrRefreshTokenRevoked              = store.ErrRefreshTokenRevoked
	ErrRefreshTokenReuseDetected        = store.ErrRefreshTokenReuseDetected
	ErrRefreshTokenExpired              = store.ErrRefreshTokenExpired
)

type MySQLStore struct {
	db *sql.DB
}

var _ store.Store = (*MySQLStore)(nil)

func Open(cfg config.DBConfig) (*sql.DB, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	maxOpen := cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = config.DefaultDBMaxOpenConns
	}
	maxIdle := cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = config.DefaultDBMaxIdleConns
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	idleSeconds := cfg.ConnMaxIdleTimeSeconds
	if idleSeconds <= 0 {
		idleSeconds = config.DefaultDBConnMaxIdleTimeSeconds
	}
	lifetimeSeconds := cfg.ConnMaxLifetimeSeconds
	if lifetimeSeconds <= 0 {
		lifetimeSeconds = config.DefaultDBConnMaxLifetimeSeconds
	}
	db.SetConnMaxLifetime(time.Duration(lifetimeSeconds) * time.Second)
	db.SetConnMaxIdleTime(time.Duration(idleSeconds) * time.Second)
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func NewStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}
