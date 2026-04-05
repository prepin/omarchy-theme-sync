package zed

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prepin/omarchy-theme-sync/internal/integrations"
	"github.com/prepin/omarchy-theme-sync/internal/palette"
)

func TestMetadata(t *testing.T) {
	i := New()
	assert.Equal(t, "zed", i.ID())
	assert.Contains(t, i.Description(), "Zed")
}

func TestDetect(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	t.Run("missing settings", func(t *testing.T) {
		d := New().Detect(context.Background())
		assert.False(t, d.Installed)
		assert.Contains(t, d.Details, "not found")
	})

	t.Run("settings present", func(t *testing.T) {
		settingsPath := filepath.Join(home, ".config", "zed", "settings.json")
		require.NoError(t, os.MkdirAll(filepath.Dir(settingsPath), 0o755))
		require.NoError(t, os.WriteFile(settingsPath, []byte("{}"), 0o644))

		d := New().Detect(context.Background())
		assert.True(t, d.Installed)
		assert.Contains(t, d.Details, "detected")
	})
}

func TestApplyAndCleanup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	theme := palette.Palette{Background: "#101010", Foreground: "#f0f0f0", Accent: "#336699"}
	paths, err := New().Apply(context.Background(), theme, integrations.ApplyOptions{})

	require.NoError(t, err)
	require.Len(t, paths, 1)
	assert.Contains(t, paths[0], "omarchy-theme-sync.json")

	raw, readErr := os.ReadFile(paths[0])
	require.NoError(t, readErr)
	assert.Contains(t, string(raw), "#101010")
	assert.Contains(t, string(raw), "#336699")

	removed, cleanupErr := New().Cleanup(context.Background(), paths, true)
	require.NoError(t, cleanupErr)
	assert.Equal(t, paths, removed)

	_, statErr := os.Stat(paths[0])
	assert.Error(t, statErr)
}
