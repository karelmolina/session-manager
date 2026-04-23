package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
)

type state int

const (
	stateMenu state = iota
	stateLoading
	stateReady
	stateError
)

const sessionsPerPage = 10

type focus int

const (
	focusProjects focus = iota
	focusSessions
)

// Model is the Bubbletea model for the session manager TUI.
type Model struct {
	state             state
	store             store.SessionStore
	storeFactory      func(string) (store.SessionStore, error)
	backend           string
	menuCursor        int
	allProjects       []store.Project
	allSessions       map[string][]store.Session
	projectCursor     int
	sessionCursor     int
	focus             focus
	selectedProjectID string
	selectedSessions  map[string]map[string]bool  // projectID -> sessionID -> selected
	width             int
	height            int
	err               error
	confirmingDelete  bool
	deleteTarget      []string
	sessionPage       int
	justDeleted       bool
}

// NewModel creates a new TUI model with the given store factory.
func NewModel(factory func(string) (store.SessionStore, error)) Model {
	return Model{
		state:            stateMenu,
		storeFactory:     factory,
		focus:            focusProjects,
		projectCursor:    0,
		selectedSessions: make(map[string]map[string]bool),
		sessionPage:      0,
	}
}

// Init implements bubbletea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

type dataLoadedMsg struct {
	projects []store.Project
	sessions map[string][]store.Session
	err      error
}

func loadData(s store.SessionStore) tea.Cmd {
	return func() tea.Msg {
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
}

// currentPageSessions returns the sessions for the current page.
func (m Model) currentPageSessions() []store.Session {
	all := m.currentSessions()
	if len(all) == 0 {
		return nil
	}
	start := m.sessionPage * sessionsPerPage
	if start >= len(all) {
		return nil
	}
	end := start + sessionsPerPage
	if end > len(all) {
		end = len(all)
	}
	return all[start:end]
}

// totalPages returns the total number of pages for the current project.
func (m Model) totalPages() int {
	all := m.currentSessions()
	if len(all) == 0 {
		return 0
	}
	return (len(all) + sessionsPerPage - 1) / sessionsPerPage
}

// currentProject returns the project at the current project cursor.
func (m Model) currentProject() *store.Project {
	if m.projectCursor < 0 || m.projectCursor >= len(m.allProjects) {
		return nil
	}
	p := m.allProjects[m.projectCursor]
	return &p
}

// currentSessions returns the sessions for the currently selected project.
func (m Model) currentSessions() []store.Session {
	return m.allSessions[m.selectedProjectID]
}

// toggleSelection toggles the selection state of the session at the current session cursor.
func (m *Model) toggleSelection() {
	sessions := m.currentPageSessions()
	if m.sessionCursor < 0 || m.sessionCursor >= len(sessions) {
		return
	}
	if m.selectedSessions[m.selectedProjectID] == nil {
		m.selectedSessions[m.selectedProjectID] = make(map[string]bool)
	}
	sessionID := sessions[m.sessionCursor].ID
	if m.selectedSessions[m.selectedProjectID][sessionID] {
		delete(m.selectedSessions[m.selectedProjectID], sessionID)
	} else {
		m.selectedSessions[m.selectedProjectID][sessionID] = true
	}
}

// clearSelection clears all selected sessions for the current project.
func (m *Model) clearSelection() {
	delete(m.selectedSessions, m.selectedProjectID)
}

// getSelectedForProject returns the selected sessions for a given project.
func (m *Model) getSelectedForProject(projectID string) map[string]bool {
	if m.selectedSessions[projectID] == nil {
		return make(map[string]bool)
	}
	return m.selectedSessions[projectID]
}

// setSelectedForProject sets the selection state for a session in a given project.
func (m *Model) setSelectedForProject(projectID, sessionID string, selected bool) {
	if m.selectedSessions[projectID] == nil {
		m.selectedSessions[projectID] = make(map[string]bool)
	}
	if selected {
		m.selectedSessions[projectID][sessionID] = true
	} else {
		delete(m.selectedSessions[projectID], sessionID)
	}
}

// deleteProject deletes the currently selected project and reloads data.
func (m Model) deleteProject() tea.Cmd {
	return func() tea.Msg {
		if err := m.store.DeleteProject(m.selectedProjectID); err != nil {
			return dataLoadedMsg{err: err}
		}
		return reloadAfterDelete(m.store)
	}
}
