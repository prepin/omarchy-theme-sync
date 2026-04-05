package state

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwnedStoreLoadReturnsEmptyWhenMissing(t *testing.T) {
	temp := t.TempDir()
	store := NewOwnedStore(Paths{StateDir: filepath.Join(temp, "state")})

	owned, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, owned.Files)
	assert.Len(t, owned.Files, 0)
}

func TestOwnedStoreSaveAndLoadRoundTrip(t *testing.T) {
	temp := t.TempDir()
	store := NewOwnedStore(Paths{StateDir: filepath.Join(temp, "state")})

	want := OwnedManifest{Files: map[string][]string{
		"delta": {
			"/home/user/.config/delta/themes/omarchy.gitconfig",
			"/home/user/.gitconfig",
		},
		"lazygit": {
			"/home/user/.config/lazygit/theme.yml",
			"/home/user/.local/bin/lazygit",
		},
	}}

	require.NoError(t, store.Save(want))

	got, err := store.Load()
	require.NoError(t, err)
	require.NotNil(t, got.Files)

	assert.Equal(t, want, got)
}
