package palette

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeHex(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "hash uppercase", input: "#AABBCC", want: "#aabbcc"},
		{name: "0x prefix", input: "0xAABBCC", want: "#aabbcc"},
		{name: "plain value", input: "AABBCC", want: "#aabbcc"},
		{name: "invalid value", input: "zzzzzz", want: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeHex(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFillDefaults(t *testing.T) {
	p := Palette{
		Foreground: "#f1f1f1",
		Color1:     "#111111",
		Color2:     "#222222",
		Color3:     "#333333",
	}

	p.fillDefaults()

	require.NotEmpty(t, p.Accent)
	assert.Equal(t, "#f1f1f1", p.Accent)
	assert.Equal(t, "#f1f1f1", p.Color4)
	assert.Equal(t, "#f1f1f1", p.Color7)
	assert.Equal(t, "#111111", p.Color9)
	assert.Equal(t, "#222222", p.Color10)
	assert.Equal(t, "#333333", p.Color11)
}
