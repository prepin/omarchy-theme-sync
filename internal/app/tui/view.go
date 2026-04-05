package tui

import (
	"fmt"
	"strings"
)

func (m model) View() string {
	styles := newStyles(m.width)
	compact := m.width > 0 && m.width < 92

	var b strings.Builder

	b.WriteString(styles.Title.Render("Omarchy Theme Sync"))
	b.WriteString("\n")
	b.WriteString(styles.Subtle.Render("Manage integrations, hooks, and theme apply flows"))
	b.WriteString("\n\n")

	b.WriteString(styles.Section.Render("Hook"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  File: %s\n", truncateMiddle(m.status.Hook.FilePath, max(30, m.width-12))))
	b.WriteString(fmt.Sprintf("  Exists: %s\n", boolBadge(m.status.Hook.FileExists, styles)))
	b.WriteString(fmt.Sprintf("  Managed block: %s\n\n", boolBadge(m.status.Hook.Installed, styles)))

	b.WriteString(styles.Section.Render("Integrations"))
	b.WriteString("\n")
	if len(m.status.Integrations) == 0 {
		b.WriteString(styles.Subtle.Render("  (none)"))
		b.WriteString("\n")
	} else {
		if !compact {
			b.WriteString(styles.Subtle.Render("  Integration   Enabled   Installed   Details"))
			b.WriteString("\n")
		}

		for idx, it := range m.status.Integrations {
			pointer := "  "
			rowStyle := styles.Row
			if idx == m.cursor {
				pointer = "> "
				rowStyle = styles.RowSelected
			}

			if compact {
				row := fmt.Sprintf("%s%s  %s/%s", pointer, padRight(it.ID, 10), shortBool(it.Enabled), shortBool(it.Detection.Installed))
				b.WriteString(rowStyle.Render(row))
				b.WriteString("\n")
				b.WriteString(styles.Subtle.Render("   " + truncateMiddle(it.Detection.Details, max(18, m.width-4))))
				b.WriteString("\n")
			} else {
				row := fmt.Sprintf("%s%s   %s      %s       %s", pointer, padRight(it.ID, 11), shortBool(it.Enabled), shortBool(it.Detection.Installed), truncateMiddle(it.Detection.Details, max(30, m.width-38)))
				b.WriteString(rowStyle.Render(row))
				b.WriteString("\n")
			}
		}
	}

	b.WriteString("\n")
	if m.showHelp {
		help := "Keys: j/k move, e enable, d disable, p disable+purge, a apply all, A apply selected, h ensure hook, c cleanup all, m migrate scan, M migrate apply, r refresh, ? help, q quit"
		b.WriteString(styles.Subtle.Render(wrapText(help, max(24, m.width-2))))
		b.WriteString("\n")
	} else {
		b.WriteString(styles.Subtle.Render("Press ? for key help"))
		b.WriteString("\n")
	}

	if m.confirm != nil {
		b.WriteString("\n")
		b.WriteString(styles.Warn.Render("Confirm: " + m.confirm.Prompt))
		b.WriteString("\n")
		b.WriteString(styles.Subtle.Render("Press y to confirm, n to cancel"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.Section.Render("Status"))
	b.WriteString("\n")
	if m.busy {
		b.WriteString(styles.Warn.Render("[busy] "))
	}
	b.WriteString(truncateMiddle(m.lastMsg, max(24, m.width-2)))
	b.WriteString("\n")

	return b.String()
}

func padRight(value string, width int) string {
	if len(value) >= width {
		return value
	}

	return value + strings.Repeat(" ", width-len(value))
}

func wrapText(value string, width int) string {
	if width <= 0 || len(value) <= width {
		return value
	}

	words := strings.Fields(value)
	if len(words) == 0 {
		return value
	}

	lines := []string{}
	line := words[0]
	for _, word := range words[1:] {
		if len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
			continue
		}

		line += " " + word
	}
	lines = append(lines, line)

	return strings.Join(lines, "\n")
}

func truncateMiddle(value string, width int) string {
	if width <= 0 || len(value) <= width {
		return value
	}

	if width <= 3 {
		return value[:width]
	}

	left := (width - 1) / 2
	right := width - left - 1

	return value[:left] + "…" + value[len(value)-right:]
}

func max(a int, b int) int {
	if a > b {
		return a
	}

	return b
}
