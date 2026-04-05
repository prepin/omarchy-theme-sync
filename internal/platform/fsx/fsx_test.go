package fsx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureParentCreatesNestedDirectories(t *testing.T) {
	target := filepath.Join(t.TempDir(), "a", "b", "c", "file.txt")

	err := EnsureParent(target)

	require.NoError(t, err)
	_, statErr := os.Stat(filepath.Dir(target))
	require.NoError(t, statErr)
}

func TestAtomicWriteCreatesAndOverwritesFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "deep", "path", "data.txt")

	require.NoError(t, AtomicWrite(filePath, []byte("first"), 0o644))
	raw, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "first", string(raw))

	require.NoError(t, AtomicWrite(filePath, []byte("second"), 0o600))
	raw, err = os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, "second", string(raw))

	info, err := os.Stat(filePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}
