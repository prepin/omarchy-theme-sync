package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/prepin/omarchy-theme-sync/internal/engine"
)

type actionKind string

const (
	actionNone         actionKind = ""
	actionDisablePurge actionKind = "disable_purge"
	actionCleanupAll   actionKind = "cleanup_all"
)

type confirmState struct {
	Kind          actionKind
	IntegrationID string
	Prompt        string
}

type statusLoadedMsg struct {
	status engine.Status
	err    error
}

type actionDoneMsg struct {
	message string
	err     error
}

type model struct {
	eng      *engine.Engine
	status   engine.Status
	cursor   int
	width    int
	height   int
	busy     bool
	lastMsg  string
	showHelp bool
	confirm  *confirmState
}

func newModel(eng *engine.Engine) model {
	return model{eng: eng, busy: true, lastMsg: "Loading status..."}
}

func (m model) Init() tea.Cmd {
	return cmdLoadStatus(m.eng)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case statusLoadedMsg:
		m.busy = false
		if msg.err != nil {
			m.lastMsg = fmt.Sprintf("Error: %v", msg.err)
			return m, nil
		}

		m.status = msg.status
		if m.cursor >= len(m.status.Integrations) {
			if len(m.status.Integrations) == 0 {
				m.cursor = 0
			} else {
				m.cursor = len(m.status.Integrations) - 1
			}
		}

		if m.lastMsg == "Loading status..." {
			m.lastMsg = "Ready"
		}

		return m, nil
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case actionDoneMsg:
		m.busy = false
		if msg.err != nil {
			m.lastMsg = fmt.Sprintf("Error: %v", msg.err)
			return m, nil
		}

		if msg.message != "" {
			m.lastMsg = msg.message
		}

		m.confirm = nil
		m.busy = true
		return m, cmdLoadStatus(m.eng)
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.confirm != nil {
		switch key {
		case "y", "Y":
			m.busy = true
			switch m.confirm.Kind {
			case actionDisablePurge:
				id := m.confirm.IntegrationID
				return m, cmdDisableIntegration(m.eng, id, true)
			case actionCleanupAll:
				return m, cmdCleanupAll(m.eng)
			}
		case "n", "N", "esc":
			m.confirm = nil
			m.lastMsg = "Cancelled"
			return m, nil
		}

		return m, nil
	}

	if m.busy {
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
		return m, nil
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil
	case "down", "j":
		if m.cursor < len(m.status.Integrations)-1 {
			m.cursor++
		}
		return m, nil
	case "r":
		m.busy = true
		return m, cmdLoadStatus(m.eng)
	case "e":
		selected, ok := m.selectedIntegration()
		if !ok {
			return m, nil
		}
		m.busy = true
		return m, cmdEnableIntegration(m.eng, selected.ID)
	case "d":
		selected, ok := m.selectedIntegration()
		if !ok {
			return m, nil
		}
		m.busy = true
		return m, cmdDisableIntegration(m.eng, selected.ID, false)
	case "p":
		selected, ok := m.selectedIntegration()
		if !ok {
			return m, nil
		}
		m.confirm = &confirmState{
			Kind:          actionDisablePurge,
			IntegrationID: selected.ID,
			Prompt:        fmt.Sprintf("Disable %s and purge managed files?", selected.ID),
		}
		return m, nil
	case "a":
		m.busy = true
		return m, cmdApplyAll(m.eng)
	case "A":
		selected, ok := m.selectedIntegration()
		if !ok {
			return m, nil
		}
		m.busy = true
		return m, cmdApplyOne(m.eng, selected.ID)
	case "h":
		m.busy = true
		return m, cmdEnsureHook(m.eng)
	case "c":
		m.confirm = &confirmState{Kind: actionCleanupAll, Prompt: "Cleanup all managed resources?"}
		return m, nil
	case "m":
		m.busy = true
		return m, cmdMigrateLegacy(m.eng, false)
	case "M":
		m.busy = true
		return m, cmdMigrateLegacy(m.eng, true)
	}

	return m, nil
}

func (m model) selectedIntegration() (engine.IntegrationStatus, bool) {
	if len(m.status.Integrations) == 0 {
		return engine.IntegrationStatus{}, false
	}

	if m.cursor < 0 || m.cursor >= len(m.status.Integrations) {
		return engine.IntegrationStatus{}, false
	}

	return m.status.Integrations[m.cursor], true
}

func cmdLoadStatus(eng *engine.Engine) tea.Cmd {
	return func() tea.Msg {
		status, err := eng.Detect(context.Background())
		return statusLoadedMsg{status: status, err: err}
	}
}

func cmdEnableIntegration(eng *engine.Engine, id string) tea.Cmd {
	return func() tea.Msg {
		err := eng.EnableIntegration(id)
		if err != nil {
			return actionDoneMsg{err: err}
		}

		return actionDoneMsg{message: fmt.Sprintf("Enabled %s", id)}
	}
}

func cmdDisableIntegration(eng *engine.Engine, id string, purge bool) tea.Cmd {
	return func() tea.Msg {
		err := eng.DisableIntegration(context.Background(), id, purge)
		if err != nil {
			return actionDoneMsg{err: err}
		}

		if purge {
			return actionDoneMsg{message: fmt.Sprintf("Disabled %s (purged)", id)}
		}

		return actionDoneMsg{message: fmt.Sprintf("Disabled %s", id)}
	}
}

func cmdApplyAll(eng *engine.Engine) tea.Cmd {
	return func() tea.Msg {
		summary, err := eng.Apply(context.Background(), "", "")
		if err != nil {
			return actionDoneMsg{err: err}
		}

		msg := fmt.Sprintf("Applied theme %s to: %s", summary.ThemeName, strings.Join(summary.Applied, ", "))
		if len(summary.Applied) == 0 {
			msg = fmt.Sprintf("Applied theme %s (no enabled integrations)", summary.ThemeName)
		}

		if len(summary.Failed) > 0 {
			failed := make([]string, 0, len(summary.Failed))
			for id := range summary.Failed {
				failed = append(failed, id)
			}
			return actionDoneMsg{message: msg + "; failed: " + strings.Join(failed, ", "), err: fmt.Errorf("one or more integrations failed")}
		}

		return actionDoneMsg{message: msg}
	}
}

func cmdApplyOne(eng *engine.Engine, id string) tea.Cmd {
	return func() tea.Msg {
		summary, err := eng.Apply(context.Background(), "", id)
		if err != nil {
			return actionDoneMsg{err: err}
		}

		if len(summary.Failed) > 0 {
			return actionDoneMsg{message: fmt.Sprintf("Apply failed for %s", id), err: fmt.Errorf("integration apply failed")}
		}

		if len(summary.Applied) == 0 {
			return actionDoneMsg{message: fmt.Sprintf("%s is not enabled", id)}
		}

		return actionDoneMsg{message: fmt.Sprintf("Applied %s for theme %s", id, summary.ThemeName)}
	}
}

func cmdEnsureHook(eng *engine.Engine) tea.Cmd {
	return func() tea.Msg {
		if err := eng.EnsureHook(); err != nil {
			return actionDoneMsg{err: err}
		}

		return actionDoneMsg{message: "Managed hook block ensured"}
	}
}

func cmdCleanupAll(eng *engine.Engine) tea.Cmd {
	return func() tea.Msg {
		cleaned, err := eng.CleanupAll(context.Background(), false)
		if err != nil {
			return actionDoneMsg{err: err}
		}

		count := 0
		for _, paths := range cleaned {
			count += len(paths)
		}

		return actionDoneMsg{message: fmt.Sprintf("Cleanup completed (%d tracked paths)", count)}
	}
}

func cmdMigrateLegacy(eng *engine.Engine, apply bool) tea.Cmd {
	return func() tea.Msg {
		findings, err := eng.MigrateLegacy(apply)
		if err != nil {
			return actionDoneMsg{err: err}
		}

		return actionDoneMsg{message: strings.Join(findings, " | ")}
	}
}
