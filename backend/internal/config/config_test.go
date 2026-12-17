package config

import (
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
)

func TestDBConfigDSNAlwaysDisablesMultiStatements(t *testing.T) {
	t.Run("fields mode", func(t *testing.T) {
		cfg := DBConfig{
			Host:     "127.0.0.1",
			Port:     "3306",
			User:     "mysso",
			Password: "secret",
			Name:     "mysso_db",
		}
		dsn, err := cfg.DSN()
		if err != nil {
			t.Fatalf("DSN() returned error: %v", err)
		}
		parsed, err := gomysql.ParseDSN(dsn)
		if err != nil {
			t.Fatalf("ParseDSN() returned error: %v", err)
		}
		if parsed.MultiStatements {
			t.Fatalf("expected MultiStatements=false, got true in DSN %q", dsn)
		}
		if parsed.AllowAllFiles {
			t.Fatalf("expected AllowAllFiles=false, got true")
		}
	})

	t.Run("url mode strips multiStatements=true", func(t *testing.T) {
		cfg := DBConfig{
			URL: "mysql://mysso:secret@127.0.0.1:3306/mysso_db?multiStatements=true&allowAllFiles=true&charset=utf8mb4",
		}
		dsn, err := cfg.DSN()
		if err != nil {
			t.Fatalf("DSN() returned error: %v", err)
		}
		parsed, err := gomysql.ParseDSN(dsn)
		if err != nil {
			t.Fatalf("ParseDSN() returned error: %v", err)
		}
		if parsed.MultiStatements {
			t.Fatalf("expected MultiStatements=false even when URL passes multiStatements=true, got DSN %q", dsn)
		}
		if parsed.AllowAllFiles {
			t.Fatalf("expected AllowAllFiles=false even when URL passes allowAllFiles=true, got DSN %q", dsn)
		}
	})
}
