package passwordpolicy

import (
	"testing"

	"mysso/backend/internal/store/memory"
)

func TestLoadFromStoreMatchesLoaderClampSemantics(t *testing.T) {
	st := memory.NewStore()
	if err := st.UpsertSettings(map[string]string{
		"password_min_length": "0",
		"password_max_length": "0",
	}); err != nil {
		t.Fatalf("UpsertSettings: %v", err)
	}
	policy := LoadFromStore(st)
	if policy.MinLength != MinAllowedMinLength || policy.MaxLength != MinAllowedMaxLength {
		t.Fatalf("expected zero settings clamped to %d/%d like settings loader, got %d/%d",
			MinAllowedMinLength, MinAllowedMaxLength, policy.MinLength, policy.MaxLength)
	}

	defaults := LoadFromStore(memory.NewStore())
	if defaults.MinLength != DefaultMinLength || defaults.MaxLength != DefaultMaxLength {
		t.Fatalf("expected missing settings to use defaults %d/%d, got %d/%d",
			DefaultMinLength, DefaultMaxLength, defaults.MinLength, defaults.MaxLength)
	}
}
