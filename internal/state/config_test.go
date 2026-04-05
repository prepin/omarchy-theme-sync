package state

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigStoreLoadReturnsDefaultsWhenFileMissing(t *testing.T) {
	temp := t.TempDir()
	store := NewConfigStore(Paths{ConfigDir: filepath.Join(temp, "cfg")})

	cfg, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, cfg.Integrations)
	assert.Contains(t, cfg.Integrations, "delta")
	assert.Contains(t, cfg.Integrations, "lazygit")
	assert.Contains(t, cfg.Integrations, "zed")
	assert.Equal(t, "wrapper", cfg.Integrations["lazygit"].Mode)
}

func TestConfigStoreSaveAndLoadRoundTrip(t *testing.T) {
	temp := t.TempDir()
	store := NewConfigStore(Paths{ConfigDir: filepath.Join(temp, "cfg")})

	want := Config{Integrations: map[string]IntegrationConfig{
		"delta": {
			Enabled: true,
		},
		"lazygit": {
			Enabled: true,
			Mode:    "wrapper",
		},
	}}

	require.NoError(t, store.Save(want))

	got, err := store.Load()
	require.NoError(t, err)

	require.Contains(t, got.Integrations, "delta")
	assert.True(t, got.Integrations["delta"].Enabled)
	require.Contains(t, got.Integrations, "lazygit")
	assert.Equal(t, "wrapper", got.Integrations["lazygit"].Mode)
}
