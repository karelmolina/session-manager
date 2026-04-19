package tui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
)

type state int

const (
	stateLoading state = iota
	stateReady
	stateError
)

type itemKind int

const (
	itemProject itemKind = iota
	itemSession
)

type listItem struct {
	kind     itemKind
	project  *store.Project
	session  *store.Session
	expanded bool
	depth    int
}

// Model is the Bubbletea model for the session manager TUI.
type Model struct {
	state       state
	store       store.SessionStore
	items       []listItem
	allProjects []store.Project
	allSessions map[string][]store.Session
	expanded    map[string]bool
	cursor      int
	err         error
	width       int
	height      int
}

// NewModel creates a new TUI model with the given store.
func NewModel(s store.SessionStore) Model {
	return Model{
		state:    stateLoading,
		store:    s,
		items:    nil,
		expanded: make(map[string]bool),
	}
}

// Init implements bubbletea.Model.
func (m Model) Init() tea.Cmd {
	return loadData(m.store)
}

type dataLoadedMsg struct {
	projects []store.Project
	sessions map[string][]store.Session
	err      error
}

func (m *Model) rebuildItems() {
	m.items = nil
	for i := range m.allProjects {
		p := &m.allProjects[i]
		m.items = append(m.items, listItem{
			kind:    itemProject,
			project: p,
			depth:   0,
		})
		if m.expanded[p.ID] {
			for j := range m.allSessions[p.ID] {
				s := &m.allSessions[p.ID][j]
				m.items = append(m.items, listItem{
					kind:    itemSession,
					session: s,
					depth:   1,
				})
			}
		}
	}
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
