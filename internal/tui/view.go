package tui

import (
	"fmt"
	"hash/crc32"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/karelmolina/session-manager/internal/store"
)

var projectColors = []lipgloss.Color{
	lipgloss.Color("#FF5555"), // red
	lipgloss.Color("#50FA7B"), // green
	lipgloss.Color("#8BE9FD"), // cyan
	lipgloss.Color("#BD93F9"), // purple
	lipgloss.Color("#FFB86C"), // orange
	lipgloss.Color("#FF79C6"), // pink
}

func projectColor(name string) lipgloss.Color {
	idx := crc32.ChecksumIEEE([]byte(name)) % uint32(len(projectColors))
	return projectColors[idx]
}

// displayName returns the project name, falling back to the worktree basename if empty.
func displayName(p store.Project) string {
	if p.Name != "" {
		return p.Name
	}
	// Fallback: use the last component of the worktree path
	parts := strings.Split(strings.TrimRight(p.Worktree, "/"), "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return p.ID
}

// View implements bubbletea.Model.
func (m Model) View() string {
	switch m.state {
	case stateMenu:
		return m.renderMenu()
	case stateLoading:
		return "Loading..."
	case stateError:
		if m.err != nil {
			return fmt.Sprintf("Error: %v\n\nCheck the database path and try again.", m.err)
		}
		return "Error occurred"
	case stateReady:
		return m.renderReady()
	}
	return ""
}

func (m Model) renderMenu() string {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}

	backends := []string{"opencode", "claude"}

	var lines []string
	lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9")).Render(logoASCII))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Select a backend:"))
	lines = append(lines, "")

	for i, b := range backends {
		cursor := "  "
		if m.menuCursor == i {
			cursor = "> "
		}
		lines = append(lines, cursor+b)
	}

	content := strings.Join(lines, "\n")
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m Model) renderReady() string {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}

	leftWidth := clamp(int(float64(m.width)*0.4), 20, 50)
	rightWidth := m.width - leftWidth - 1 // -1 for divider/spacing
	if rightWidth < 20 {
		rightWidth = 20
	}

	leftPanel := m.renderLeftPanel(leftWidth)
	rightPanel := m.renderRightPanel(rightWidth)

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	footer := m.renderFooter()

	return body + "\n" + footer
}

func (m Model) renderLeftPanel(width int) string {
	style := lipgloss.NewStyle().Width(width)
	if m.focus == focusProjects {
		style = style.Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#BD93F9"))
	} else {
		style = style.Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#6272A4"))
	}

	var content string
	if len(m.allProjects) == 0 {
		content = "No projects found."
	} else {
		var lines []string
		for i, p := range m.allProjects {
			cursor := "  "
			if m.focus == focusProjects && m.projectCursor == i {
				cursor = "> "
			}
			name := displayName(p)
			icon := lipgloss.NewStyle().Foreground(projectColor(name)).Render("●")
			line := fmt.Sprintf("%s%s %s (%d)", cursor, icon, name, p.SessionCount)
			lines = append(lines, line)
		}
		content = strings.Join(lines, "\n")
	}

	return style.Render(content)
}

func (m Model) renderRightPanel(width int) string {
	style := lipgloss.NewStyle().Width(width)
	if m.focus == focusSessions {
		style = style.Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#BD93F9"))
	} else {
		style = style.Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#6272A4"))
	}

	allSessions := m.currentSessions()
	visibleSessions := m.currentPageSessions()
	var content string
	if len(visibleSessions) == 0 {
		content = "No sessions for this project."
	} else {
		var lines []string
		for i, s := range visibleSessions {
			cursor := "  "
			if m.focus == focusSessions && m.sessionCursor == i {
				cursor = "> "
			}
			selected := "☐"
			if m.selectedSessions[m.selectedProjectID] != nil && m.selectedSessions[m.selectedProjectID][s.ID] {
				selected = "☑"
			}
			line := fmt.Sprintf("%s%s %s | %s | Messages: %d",
				cursor, selected, s.Title,
				s.TimeUpdated.Format("2006-01-02 15:04"),
				s.MessageCount,
			)
			lines = append(lines, line)
		}
		if len(allSessions) > 0 {
			indicator := fmt.Sprintf("Page %d of %d", m.sessionPage+1, m.totalPages())
			lines = append(lines, "", indicator)
		}
		content = strings.Join(lines, "\n")
	}

	return style.Render(content)
}

func (m Model) renderFooter() string {
	if m.confirmingDelete {
		return fmt.Sprintf("Delete %d session(s)? [Y/N]", len(m.deleteTarget))
	}

	var help string
	if m.focus == focusProjects {
		help = "j/k: navigate | h/l: switch panel | Shift+D: delete project | q: quit"
	} else {
		help = "j/k: navigate | h/l: switch panel | n/p: page | Space: select | d: delete | D: bulk delete | q: quit"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#6272A4")).Render(help)
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
