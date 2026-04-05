package zed

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/prepin/omarchy-theme-sync/internal/integrations"
	"github.com/prepin/omarchy-theme-sync/internal/palette"
	"github.com/prepin/omarchy-theme-sync/internal/platform/fsx"
)

type Integration struct{}

func New() *Integration {
	return &Integration{}
}

func (i *Integration) ID() string {
	return "zed"
}

func (i *Integration) Description() string {
	return "Zed theme synchronization"
}

func (i *Integration) Detect(ctx context.Context) integrations.Detection {
	_ = ctx
	home, err := os.UserHomeDir()
	if err != nil {
		return integrations.Detection{Installed: false, Details: "unable to resolve home directory"}
	}

	settingsPath := filepath.Join(home, ".config", "zed", "settings.json")
	if _, err := os.Stat(settingsPath); err != nil {
		return integrations.Detection{Installed: false, Details: "~/.config/zed/settings.json not found"}
	}

	return integrations.Detection{Installed: true, Details: "zed config detected"}
}

func (i *Integration) Apply(ctx context.Context, theme palette.Palette, opts integrations.ApplyOptions) ([]string, error) {
	_ = ctx
	_ = opts

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}

	themePath := filepath.Join(home, ".config", "zed", "themes", "omarchy-theme-sync.json")
	content := fmt.Sprintf(`{
  "$schema": "https://zed.dev/schema/themes/v0.2.0.json",
  "name": "Omarchy Theme Sync",
  "author": "omarchy-theme-sync",
  "themes": [
    {
      "name": "Omarchy Theme Sync",
      "appearance": "dark",
      "style": {
        "background": "%s",
        "foreground": "%s",
        "text": "%s",
        "text.accent": "%s",
        "editor.background": "%s",
        "editor.foreground": "%s",
        "terminal.background": "%s",
        "terminal.foreground": "%s"
      }
    }
  ]
}
`, theme.Background, theme.Foreground, theme.Foreground, theme.Accent, theme.Background, theme.Foreground, theme.Background, theme.Foreground)

	if err := fsx.AtomicWrite(themePath, []byte(content), 0o644); err != nil {
		return nil, fmt.Errorf("write zed theme file: %w", err)
	}

	return []string{themePath}, nil
}

func (i *Integration) Cleanup(ctx context.Context, owned []string, purge bool) ([]string, error) {
	_ = ctx
	_ = purge

	removed := make([]string, 0)
	for _, path := range owned {
		if strings.HasSuffix(path, "omarchy-theme-sync.json") {
			if err := os.Remove(path); err == nil {
				removed = append(removed, path)
			}
		}
	}

	return removed, nil
}
