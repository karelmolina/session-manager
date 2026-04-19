package tui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
)

// mockStore is a test double for store.SessionStore.
type mockStore struct {
	projects []store.Project
	sessions map[string][]store.Session
	err      error
}

func (m *mockStore) ListProjects() ([]store.Project, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.projects, nil
}

func (m *mockStore) ListSessions(projectID string) ([]store.Session, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.sessions[projectID], nil
}

func (m *mockStore) Close() error { return nil }

func TestModel_Init(t *testing.T) {
	m := NewModel(&mockStore{})
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init() returned nil cmd")
	}
	// Execute the command to verify it returns a dataLoadedMsg
	msg := cmd()
	if _, ok := msg.(dataLoadedMsg); !ok {
		t.Fatalf("Init() cmd returned %T, want dataLoadedMsg", msg)
	}
}

func TestModel_Update_KeyNavigation(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
	}
	m := NewModel(mock)
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.rebuildItems()

	tests := []struct {
		name       string
		key        tea.KeyMsg
		wantCursor int
	}{
		{
			name:       "down arrow moves cursor down",
			key:        tea.KeyMsg{Type: tea.KeyDown},
			wantCursor: 1,
		},
		{
			name:       "j moves cursor down",
			key:        tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}},
			wantCursor: 1,
		},
		{
			name:       "up arrow moves cursor up",
			key:        tea.KeyMsg{Type: tea.KeyUp},
			wantCursor: 0,
		},
		{
			name:       "k moves cursor up",
			key:        tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}},
			wantCursor: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset cursor for each test
			m.cursor = 0
			newM, _ := m.Update(tt.key)
			model := newM.(Model)
			if model.cursor != tt.wantCursor {
				t.Errorf("cursor = %d, want %d", model.cursor, tt.wantCursor)
			}
		})
	}
}

func TestModel_Update_CursorBounds(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}
	m := NewModel(mock)
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.rebuildItems()

	t.Run("cursor does not go below zero", func(t *testing.T) {
		m.cursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		model := newM.(Model)
		if model.cursor != 0 {
			t.Errorf("cursor = %d, want 0", model.cursor)
		}
	})

	t.Run("cursor does not exceed last item", func(t *testing.T) {
		m.cursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		model := newM.(Model)
		if model.cursor != 0 {
			t.Errorf("cursor = %d, want 0", model.cursor)
		}
	})
}

func TestModel_Update_ExpandCollapse(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session 1"},
				{ID: "11", Title: "Session 2"},
			},
		},
	}
	m := NewModel(mock)
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.rebuildItems()

	t.Run("enter expands project", func(t *testing.T) {
		m.cursor = 0
		m.expanded["1"] = false
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if !model.expanded["1"] {
			t.Error("expected project to be expanded")
		}
		if len(model.items) != 3 {
			t.Fatalf("expected 3 items after expand, got %d", len(model.items))
		}
		if model.items[1].kind != itemSession {
			t.Errorf("item[1].kind = %v, want itemSession", model.items[1].kind)
		}
		if model.items[1].session.ID != "10" {
			t.Errorf("item[1].session.ID = %s, want 10", model.items[1].session.ID)
		}
	})

	t.Run("enter collapses project", func(t *testing.T) {
		m.cursor = 0
		m.expanded["1"] = true
		m.rebuildItems()
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.expanded["1"] {
			t.Error("expected project to be collapsed")
		}
		if len(model.items) != 1 {
			t.Fatalf("expected 1 item after collapse, got %d", len(model.items))
		}
	})
}

func TestModel_Update_Quit(t *testing.T) {
	m := NewModel(&mockStore{})
	m.state = stateReady

	tests := []struct {
		name string
		key  tea.KeyMsg
	}{
		{
			name: "q quits",
			key:  tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}},
		},
		{
			name: "ctrl+c quits",
			key:  tea.KeyMsg{Type: tea.KeyCtrlC},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := m.Update(tt.key)
			if cmd == nil {
				t.Fatal("expected quit command, got nil")
			}
			msg := cmd()
			if _, ok := msg.(tea.QuitMsg); !ok {
				t.Fatalf("cmd returned %T, want tea.QuitMsg", msg)
			}
		})
	}
}

func TestModel_Update_DataLoaded(t *testing.T) {
	mock := &mockStore{}
	m := NewModel(mock)
	m.state = stateLoading

	projects := []store.Project{
		{ID: "1", Name: "Project A"},
		{ID: "2", Name: "Project B"},
	}
	sessions := map[string][]store.Session{
		"1": {{ID: "10", Title: "Session 1"}},
	}

	msg := dataLoadedMsg{projects: projects, sessions: sessions}
	newM, _ := m.Update(msg)
	model := newM.(Model)

	if model.state != stateReady {
		t.Errorf("state = %v, want stateReady", model.state)
	}
	if len(model.items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(model.items))
	}
	if model.items[0].project.Name != "Project A" {
		t.Errorf("items[0].project.Name = %q, want 'Project A'", model.items[0].project.Name)
	}
}

func TestModel_Update_DataLoadedError(t *testing.T) {
	mock := &mockStore{}
	m := NewModel(mock)
	m.state = stateLoading

	msg := dataLoadedMsg{err: errors.New("db error")}
	newM, _ := m.Update(msg)
	model := newM.(Model)

	if model.state != stateError {
		t.Errorf("state = %v, want stateError", model.state)
	}
	if model.err == nil {
		t.Fatal("expected error, got nil")
	}
}
