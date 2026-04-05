package tui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrapText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
	}{
		{
			name:  "keeps short text",
			input: "short line",
			width: 20,
		},
		{
			name:  "wraps longer sentence",
			input: "one two three four five six seven",
			width: 10,
		},
		{
			name:  "zero width returns input",
			input: "no wrap expected",
			width: 0,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := wrapText(tt.input, tt.width)
			require.NotEmpty(t, got)

			if tt.width > 0 {
				lines := strings.Split(got, "\n")
				for _, line := range lines {
					assert.LessOrEqual(t, len(line), max(len(longestWord(tt.input)), tt.width))
				}
			}

			if tt.width == 0 || len(tt.input) <= tt.width {
				assert.Equal(t, tt.input, got)
			}
		})
	}
}

func TestTruncateMiddle(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
		want  string
	}{
		{
			name:  "no truncate when short",
			input: "abcdef",
			width: 10,
			want:  "abcdef",
		},
		{
			name:  "truncate with ellipsis",
			input: "abcdefghijklmnopqrstuvwxyz",
			width: 9,
			want:  "abcd…wxyz",
		},
		{
			name:  "very small width",
			input: "abcdef",
			width: 3,
			want:  "abc",
		},
		{
			name:  "non-positive width",
			input: "abcdef",
			width: 0,
			want:  "abcdef",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := truncateMiddle(tt.input, tt.width)
			assert.Equal(t, tt.want, got)
		})
	}
}

func longestWord(input string) string {
	words := strings.Fields(input)
	if len(words) == 0 {
		return ""
	}

	longest := words[0]
	for _, word := range words[1:] {
		if len(word) > len(longest) {
			longest = word
		}
	}

	return longest
}
