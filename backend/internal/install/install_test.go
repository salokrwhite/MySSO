package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitSQLBaselineSplitsCleanly(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "migrations", "001_init.sql"))
	if err != nil {
		t.Fatalf("read 001_init.sql: %v", err)
	}
	stmts := splitSQLStatements(string(raw))
	if len(stmts) == 0 {
		t.Fatalf("expected SQL statements from 001_init.sql")
	}

	createTableCount := 0
	for _, stmt := range stmts {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		upper := strings.ToUpper(trimmed)
		if strings.HasPrefix(upper, "CREATE TABLE ") {
			if !strings.HasPrefix(upper, "CREATE TABLE IF NOT EXISTS ") {
				t.Errorf("CREATE TABLE statement missing IF NOT EXISTS: %.80s", trimmed)
			}
			createTableCount++
		}
	}
	if createTableCount != 42 {
		t.Fatalf("expected 42 CREATE TABLE statements in 001_init.sql baseline, got %d", createTableCount)
	}
}

func TestValidateCleanInstallURL(t *testing.T) {
	got, err := validateCleanInstallURL("public_base_url", "https://account.example.com/", false)
	if err != nil || got != "https://account.example.com" {
		t.Fatalf("unexpected result: got=%q err=%v", got, err)
	}
	if _, err := validateCleanInstallURL("public_base_url", "https://user:pass@example.com", false); err == nil {
		t.Fatalf("expected error for URL with credentials")
	}
	if _, err := validateCleanInstallURL("public_base_url", "ftp://example.com", false); err == nil {
		t.Fatalf("expected error for non-http scheme")
	}
}
