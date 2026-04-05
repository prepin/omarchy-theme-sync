package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/prepin/omarchy-theme-sync/internal/engine"
)

func Run(eng *engine.Engine) error {
	program := tea.NewProgram(newModel(eng), tea.WithAltScreen())
	_, err := program.Run()

	return err
}
