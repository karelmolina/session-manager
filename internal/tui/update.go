package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Update implements bubbletea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case tea.KeyDown:
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
			return m, nil
		case tea.KeyEnter:
			if m.cursor < len(m.items) && m.items[m.cursor].kind == itemProject {
				pid := m.items[m.cursor].project.ID
				m.expanded[pid] = !m.expanded[pid]
				m.rebuildItems()
			}
			return m, nil
		case tea.KeyRunes:
			if len(msg.Runes) == 1 {
				switch msg.Runes[0] {
				case 'q':
					return m, tea.Quit
				case 'k':
					if m.cursor > 0 {
						m.cursor--
					}
					return m, nil
				case 'j':
					if m.cursor < len(m.items)-1 {
						m.cursor++
					}
					return m, nil
				}
			}
		}

	case dataLoadedMsg:
		if msg.err != nil {
			m.state = stateError
			m.err = msg.err
			return m, nil
		}
		m.state = stateReady
		m.allProjects = msg.projects
		m.allSessions = msg.sessions
		m.rebuildItems()
		return m, nil
	}

	return m, nil
}
