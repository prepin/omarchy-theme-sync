package lazygit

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
	assert.Equal(t, "lazygit", i.ID())
	assert.Contains(t, i.Description(), "lazygit")
}

func TestDetect(t *testing.T) {
	t.Run("not installed", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		d := New().Detect(context.Background())
		assert.False(t, d.Installed)
		assert.Contains(t, d.Details, "not found")
	})

	t.Run("installed", func(t *testing.T) {
		binDir := t.TempDir()
		fake := filepath.Join(binDir, "lazygit")
		require.NoError(t, os.WriteFile(fake, []byte("#!/bin/bash\nexit 0\n"), 0o755))
		t.Setenv("PATH", binDir)

		d := New().Detect(context.Background())
		assert.True(t, d.Installed)
		assert.Contains(t, d.Details, "detected")
	})
}

func TestApplyWithoutWrapperMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	theme := palette.Palette{Accent: "#112233", Foreground: "#eeeeee", Color0: "#111111", Color1: "#ff0000"}
	paths, err := New().Apply(context.Background(), theme, integrations.ApplyOptions{Mode: ""})

	require.NoError(t, err)
	require.Len(t, paths, 1)
	assert.True(t, filepath.IsAbs(paths[0]))
	assert.Contains(t, paths[0], ".config/lazygit/theme.yml")

	raw, readErr := os.ReadFile(paths[0])
	require.NoError(t, readErr)
	assert.Contains(t, string(raw), "'#112233'")

	wrapperPath := filepath.Join(home, ".local", "bin", "lazygit")
	_, statErr := os.Stat(wrapperPath)
	assert.Error(t, statErr)
}

func TestApplyWithWrapperModeAndCleanup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	theme := palette.Palette{Accent: "#334455", Foreground: "#dddddd", Color0: "#000000", Color1: "#ff1111"}
	paths, err := New().Apply(context.Background(), theme, integrations.ApplyOptions{Mode: "wrapper"})

	require.NoError(t, err)
	require.Len(t, paths, 2)

	wrapperPath := filepath.Join(home, ".local", "bin", "lazygit")
	raw, readErr := os.ReadFile(wrapperPath)
	require.NoError(t, readErr)
	assert.Contains(t, string(raw), "omarchy-theme-sync")

	removed, cleanupErr := New().Cleanup(context.Background(), paths, true)
	require.NoError(t, cleanupErr)
	assert.ElementsMatch(t, paths, removed)

	for _, p := range paths {
		_, err := os.Stat(p)
		assert.Error(t, err)
	}
}
