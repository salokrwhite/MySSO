package install

import (
	"strings"
	"testing"
)

func TestNormalizeLegacyMagicLinkTemplatesRunsIdempotentUpdates(t *testing.T) {
	state := newStubSchemaState()
	db := openStubSchemaDB(t, state)

	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables:  map[string]bool{"system_settings": true},
		columns: map[string]bool{"system_settings.setting_key": true, "system_settings.setting_value": true},
		indexes: map[string]bool{},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	if err := normalizeLegacyMagicLinkTemplates(db); err != nil {
		t.Fatalf("normalizeLegacyMagicLinkTemplates: %v", err)
	}
	if len(state.execLog) != 4 {
		t.Fatalf("expected 4 legacy template UPDATE statements, got %d: %v", len(state.execLog), state.execLog)
	}
	for _, q := range state.execLog {
		if !strings.Contains(q, "UPDATE system_settings SET setting_value = ?") || !strings.Contains(q, "AND setting_value = ?") {
			t.Fatalf("expected exact-match guarded UPDATE, got %q", q)
		}
	}
}
