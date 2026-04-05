package delta

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveIncludeBlock_RemovesManagedIncludeOnly(t *testing.T) {
	input := "[user]\n" +
		"    name = test\n" +
		includeStart + "\n" +
		"[include]\n" +
		"    path = /tmp/omarchy.gitconfig\n" +
		includeEnd + "\n" +
		"[core]\n" +
		"    pager = delta\n"

	output := removeIncludeBlock(input)

	require.NotEmpty(t, output)
	assert.NotContains(t, output, includeStart)
	assert.NotContains(t, output, includeEnd)
	assert.Contains(t, output, "[user]")
	assert.Contains(t, output, "[core]")
	assert.NotContains(t, output, "/tmp/omarchy.gitconfig")
}

func TestRemoveIncludeBlock_AlwaysReturnsTrailingNewline(t *testing.T) {
	output := removeIncludeBlock("[core]\n    pager = delta")

	require.NotEmpty(t, output)
	assert.Equal(t, "[core]\n    pager = delta\n", output)
}
