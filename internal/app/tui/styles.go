package tui

import "github.com/charmbracelet/lipgloss"

type viewStyles struct {
	Title       lipgloss.Style
	Section     lipgloss.Style
	Subtle      lipgloss.Style
	Row         lipgloss.Style
	RowSelected lipgloss.Style
	OK          lipgloss.Style
	Bad         lipgloss.Style
	Warn        lipgloss.Style
}

func newStyles(width int) viewStyles {
	_ = width

	return viewStyles{
		Title:       lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")),
		Section:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75")),
		Subtle:      lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		Row:         lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
		RowSelected: lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("62")),
		OK:          lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true),
		Bad:         lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true),
		Warn:        lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true),
	}
}

func boolBadge(value bool, styles viewStyles) string {
	if value {
		return styles.OK.Render("yes")
	}

	return styles.Bad.Render("no")
}

func shortBool(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}
