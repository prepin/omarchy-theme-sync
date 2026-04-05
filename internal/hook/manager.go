package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	startMarker = "# >>> omarchy-theme-sync hook >>>"
	endMarker   = "# <<< omarchy-theme-sync hook <<<"
)

type Status struct {
	FilePath   string
	FileExists bool
	Installed  bool
}

type Manager struct {
	filePath string
}

func NewManager() (*Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}

	return &Manager{filePath: filepath.Join(home, ".config", "omarchy", "hooks", "theme-set")}, nil
}

func (m *Manager) FilePath() string {
	return m.filePath
}

func (m *Manager) CurrentStatus() (Status, error) {
	st := Status{FilePath: m.filePath}

	raw, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}

		return Status{}, fmt.Errorf("read hook file: %w", err)
	}

	st.FileExists = true
	content := string(raw)
	st.Installed = strings.Contains(content, startMarker) && strings.Contains(content, endMarker)

	return st, nil
}

func (m *Manager) EnsureInstalled() error {
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		return fmt.Errorf("create hook directory: %w", err)
	}

	content := "#!/bin/bash\n\n# This hook is called with the snake-cased name of the theme that has just been set.\n"

	if raw, err := os.ReadFile(m.filePath); err == nil {
		content = string(raw)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read hook file: %w", err)
	}

	content = removeBlock(content)

	block := strings.Join([]string{
		"",
		startMarker,
		"if command -v omarchy-theme-sync >/dev/null 2>&1; then",
		"  omarchy-theme-sync hook theme-set \"$1\"",
		"fi",
		endMarker,
		"",
	}, "\n")

	content += block

	if err := os.WriteFile(m.filePath, []byte(content), 0o755); err != nil {
		return fmt.Errorf("write hook file: %w", err)
	}

	return nil
}

func (m *Manager) RemoveBlock() error {
	raw, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("read hook file: %w", err)
	}

	cleaned := removeBlock(string(raw))
	if err := os.WriteFile(m.filePath, []byte(cleaned), 0o755); err != nil {
		return fmt.Errorf("write hook file: %w", err)
	}

	return nil
}

func removeBlock(content string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))

	skip := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == startMarker {
			skip = true
			continue
		}

		if trimmed == endMarker {
			skip = false
			continue
		}

		if !skip {
			out = append(out, line)
		}
	}

	result := strings.Join(out, "\n")
	result = strings.TrimRight(result, "\n") + "\n"

	return result
}
