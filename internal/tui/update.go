package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
)

// Update implements bubbletea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.state == stateMenu {
			switch msg.Type {
			case tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyUp:
				if m.menuCursor > 0 {
					m.menuCursor--
				}
				return m, nil
			case tea.KeyDown:
				if m.menuCursor < 1 {
					m.menuCursor++
				}
				return m, nil
			case tea.KeyEnter:
				return m.selectBackend()
			case tea.KeyRunes:
				if len(msg.Runes) == 1 {
					switch msg.Runes[0] {
					case 'q':
						return m, tea.Quit
					case 'j':
						if m.menuCursor < 1 {
							m.menuCursor++
						}
						return m, nil
					case 'k':
						if m.menuCursor > 0 {
							m.menuCursor--
						}
						return m, nil
					}
				}
			}
			return m, nil
		}

		if m.confirmingDelete {
			switch msg.Type {
			case tea.KeyRunes:
				if len(msg.Runes) == 1 {
					switch msg.Runes[0] {
					case 'Y', 'y':
						return m.confirmDelete()
					case 'N', 'n':
						m.confirmingDelete = false
						m.deleteTarget = nil
						return m, nil
					}
				}
			}
			return m, nil
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyUp:
			return m.navigateUp(), nil
		case tea.KeyDown:
			return m.navigateDown(), nil
		case tea.KeyTab:
			return m.switchFocusRight(), nil
		case tea.KeyShiftTab:
			return m.switchFocusLeft(), nil
		case tea.KeyEnter:
			if m.focus == focusProjects {
				return m.selectProject(), nil
			}
			return m, nil
			case tea.KeySpace:
				if m.focus == focusSessions {
					m.toggleSelection()
					return m, nil
				}
				return m, nil
			case tea.KeyRunes:
				if len(msg.Runes) == 1 {
					switch msg.Runes[0] {
					case 'q':
						return m, tea.Quit
					case 'j':
						return m.navigateDown(), nil
					case 'k':
						return m.navigateUp(), nil
					case 'h':
						return m.switchFocusLeft(), nil
					case 'l':
						return m.switchFocusRight(), nil
					case 'd':
						if m.focus == focusSessions {
							return m.deleteSingleSession()
						}
						return m, nil
					case 'D':
						if m.focus == focusProjects {
							return m.initiateProjectDelete()
						}
						return m.initiateBulkDelete()
					case 'n':
						if m.focus == focusSessions {
							return m.nextPage(), nil
						}
						return m, nil
					case 'p':
						if m.focus == focusSessions {
							return m.prevPage(), nil
						}
						return m, nil
					}
				}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case dataLoadedMsg:
		if msg.err != nil {
			m.state = stateError
			m.err = msg.err
			return m, nil
		}
		m.state = stateReady
		m.allProjects = msg.projects
		m.allSessions = msg.sessions
		if len(m.allProjects) > 0 {
			// Preserve selected project if it still exists
			found := false
			for _, p := range m.allProjects {
				if p.ID == m.selectedProjectID {
					found = true
					break
				}
			}
			if !found {
				m.selectedProjectID = m.allProjects[0].ID
				m.projectCursor = 0
				m.sessionCursor = 0
			}
			m.sessionPage = 0
		} else {
			m.selectedProjectID = ""
			m.projectCursor = 0
			m.sessionCursor = 0
			m.sessionPage = 0
		}
		// Auto-remove empty projects after session deletion
		if m.justDeleted {
			m.justDeleted = false
			if sessions, ok := m.allSessions[m.selectedProjectID]; ok && len(sessions) == 0 {
				return m, m.deleteProject()
			}
		}
		return m, nil
	}

	return m, nil
}

func (m Model) navigateUp() Model {
	switch m.focus {
	case focusProjects:
		if m.projectCursor > 0 {
			m.projectCursor--
			m.selectedProjectID = m.allProjects[m.projectCursor].ID
			m.sessionCursor = 0
			m.sessionPage = 0
		}
	case focusSessions:
		if m.sessionCursor > 0 {
			m.sessionCursor--
		}
	}
	return m
}

func (m Model) navigateDown() Model {
	switch m.focus {
	case focusProjects:
		if m.projectCursor < len(m.allProjects)-1 {
			m.projectCursor++
			m.selectedProjectID = m.allProjects[m.projectCursor].ID
			m.sessionCursor = 0
			m.sessionPage = 0
		}
	case focusSessions:
		sessions := m.currentPageSessions()
		if m.sessionCursor < len(sessions)-1 {
			m.sessionCursor++
		}
	}
	return m
}

func (m Model) nextPage() Model {
	if m.focus != focusSessions {
		return m
	}
	maxPage := m.totalPages() - 1
	if maxPage < 0 {
		maxPage = 0
	}
	if m.sessionPage < maxPage {
		m.sessionPage++
		m.sessionCursor = 0
	}
	return m
}

func (m Model) prevPage() Model {
	if m.focus != focusSessions {
		return m
	}
	if m.sessionPage > 0 {
		m.sessionPage--
		m.sessionCursor = 0
	}
	return m
}

func (m Model) switchFocusRight() Model {
	if m.focus == focusProjects {
		m.focus = focusSessions
		m.sessionCursor = 0
		m.sessionPage = 0
	}
	return m
}

func (m Model) switchFocusLeft() Model {
	if m.focus == focusSessions {
		m.focus = focusProjects
	}
	return m
}

func (m Model) selectProject() Model {
	if m.projectCursor >= 0 && m.projectCursor < len(m.allProjects) {
		newProjectID := m.allProjects[m.projectCursor].ID
		// Clear selections only if re-selecting the same project
		if newProjectID == m.selectedProjectID {
			m.clearSelection()
		}
		m.selectedProjectID = newProjectID
		m.sessionCursor = 0
		m.sessionPage = 0
	}
	return m
}

func (m Model) deleteSingleSession() (tea.Model, tea.Cmd) {
	sessions := m.currentPageSessions()
	if m.sessionCursor < 0 || m.sessionCursor >= len(sessions) {
		return m, nil
	}
	id := sessions[m.sessionCursor].ID
	m.justDeleted = true
	return m, func() tea.Msg {
		if err := m.store.DeleteSession(id); err != nil {
			return dataLoadedMsg{err: err}
		}
		return reloadAfterDelete(m.store)
	}
}

func (m Model) initiateBulkDelete() (tea.Model, tea.Cmd) {
	selectedForProject := m.getSelectedForProject(m.selectedProjectID)
	if len(selectedForProject) == 0 {
		return m, nil
	}
	m.confirmingDelete = true
	m.deleteTarget = make([]string, 0, len(selectedForProject))
	for id := range selectedForProject {
		m.deleteTarget = append(m.deleteTarget, id)
	}
	return m, nil
}

func (m Model) initiateProjectDelete() (tea.Model, tea.Cmd) {
	if len(m.allProjects) == 0 {
		return m, nil
	}
	m.confirmingDelete = true
	m.deleteTarget = []string{m.selectedProjectID}
	return m, nil
}

func (m Model) confirmDelete() (tea.Model, tea.Cmd) {
	m.confirmingDelete = false
	ids := m.deleteTarget
	selectedForProject := m.getSelectedForProject(m.selectedProjectID)
	isProjectDelete := len(ids) == 1 && !selectedForProject[ids[0]]
	m.deleteTarget = nil
	m.clearSelection()
	m.justDeleted = true

	return m, func() tea.Msg {
		if isProjectDelete {
			if err := m.store.DeleteProject(ids[0]); err != nil {
				return dataLoadedMsg{err: err}
			}
			return reloadAfterDelete(m.store)
		}
		for _, id := range ids {
			if err := m.store.DeleteSession(id); err != nil {
				return dataLoadedMsg{err: err}
			}
		}
		return reloadAfterDelete(m.store)
	}
}

func (m Model) selectBackend() (tea.Model, tea.Cmd) {
	backends := []string{"opencode", "claude"}
	backend := backends[m.menuCursor]
	s, err := m.storeFactory(backend)
	if err != nil {
		m.state = stateError
		m.err = err
		return m, nil
	}
	m.store = s
	m.backend = backend
	m.state = stateLoading
	return m, loadData(m.store)
}

func reloadAfterDelete(s store.SessionStore) tea.Msg {
	projects, err := s.ListProjects()
	if err != nil {
		return dataLoadedMsg{err: err}
	}

	sessions := make(map[string][]store.Session)
	for _, p := range projects {
		ss, err := s.ListSessions(p.ID)
		if err != nil {
			return dataLoadedMsg{err: err}
		}
		sessions[p.ID] = ss
	}

	return dataLoadedMsg{
		projects: projects,
		sessions: sessions,
	}
}
