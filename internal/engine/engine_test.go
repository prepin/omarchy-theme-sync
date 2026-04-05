package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prepin/omarchy-theme-sync/internal/state"
)

func TestUniqueAppend(t *testing.T) {
	base := []string{"a", "b", "a"}
	extra := []string{"b", "c", "d", "c"}

	got := uniqueAppend(base, extra)

	require.NotEmpty(t, got)
	assert.Equal(t, []string{"a", "b", "c", "d"}, got)
}

func TestFilterOut(t *testing.T) {
	got := filterOut([]string{"a", "b", "c"}, []string{"b", "x"})

	assert.Equal(t, []string{"a", "c"}, got)
}

func TestAnyEnabled(t *testing.T) {
	cfg := state.Config{Integrations: map[string]state.IntegrationConfig{
		"delta": {Enabled: false},
		"zed":   {Enabled: true},
	}}

	assert.True(t, anyEnabled(cfg))

	cfg.Integrations["zed"] = state.IntegrationConfig{Enabled: false}
	assert.False(t, anyEnabled(cfg))
}
