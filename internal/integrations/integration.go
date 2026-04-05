package integrations

import (
	"context"

	"github.com/prepin/omarchy-theme-sync/internal/palette"
)

type Detection struct {
	Installed bool
	Details   string
}

type ApplyOptions struct {
	Mode string
}

type Integration interface {
	ID() string
	Description() string
	Detect(ctx context.Context) Detection
	Apply(ctx context.Context, theme palette.Palette, opts ApplyOptions) ([]string, error)
	Cleanup(ctx context.Context, owned []string, purge bool) ([]string, error)
}
