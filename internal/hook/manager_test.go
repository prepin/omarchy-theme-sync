package hook

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveBlock_RemovesManagedSectionAndKeepsOtherContent(t *testing.T) {
	input := "#!/bin/bash\n" +
		"echo before\n" +
		startMarker + "\n" +
		"omarchy-theme-sync hook theme-set \"$1\"\n" +
		endMarker + "\n" +
		"echo after\n"

	output := removeBlock(input)

	require.NotEmpty(t, output)
	assert.NotContains(t, output, startMarker)
	assert.NotContains(t, output, endMarker)
	assert.Contains(t, output, "echo before")
	assert.Contains(t, output, "echo after")
	assert.Equal(t, "#!/bin/bash\necho before\necho after\n", output)
}

func TestRemoveBlock_NoManagedSectionKeepsFile(t *testing.T) {
	input := "#!/bin/bash\necho hello\n"

	output := removeBlock(input)

	require.NotEmpty(t, output)
	assert.Equal(t, input, output)
}
