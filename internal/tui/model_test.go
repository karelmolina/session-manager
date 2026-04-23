package tui

import (
	"errors"
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
)

// mockStore is a test double for store.SessionStore.
type mockStore struct {
	projects       []store.Project
	sessions       map[string][]store.Session
	err            error
	deletedSession string
	deletedProject string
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

func (m *mockStore) DeleteSession(id string) error {
	m.deletedSession = id
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockStore) DeleteProject(id string) error {
	m.deletedProject = id
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockStore) Close() error { return nil }

func TestModel_Init(t *testing.T) {
	factory := func(string) (store.SessionStore, error) { return &mockStore{}, nil }
	m := NewModel(factory)
	if m.state != stateMenu {
		t.Errorf("state = %v, want stateMenu", m.state)
	}
	if m.store != nil {
		t.Error("expected store to be nil initially")
	}
	if m.storeFactory == nil {
		t.Error("expected storeFactory to be set")
	}
	cmd := m.Init()
	if cmd != nil {
		t.Errorf("Init() returned %v, want nil", cmd)
	}
	if m.sessionPage != 0 {
		t.Errorf("sessionPage = %d, want 0", m.sessionPage)
	}
}

func TestModel_MenuNavigation(t *testing.T) {
	factory := func(string) (store.SessionStore, error) { return &mockStore{}, nil }
	m := NewModel(factory)

	tests := []struct {
		name string
		key  tea.KeyMsg
		want int
	}{
		{"down moves cursor", tea.KeyMsg{Type: tea.KeyDown}, 1},
		{"j moves cursor", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}, 1},
		{"up moves cursor back", tea.KeyMsg{Type: tea.KeyUp}, 0},
		{"k moves cursor back", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newM, _ := m.Update(tt.key)
			model := newM.(Model)
			if model.menuCursor != tt.want {
				t.Errorf("menuCursor = %d, want %d", model.menuCursor, tt.want)
			}
			m = model
		})
	}

	t.Run("up at top stays at 0", func(t *testing.T) {
		m2 := NewModel(factory)
		newM, _ := m2.Update(tea.KeyMsg{Type: tea.KeyUp})
		model := newM.(Model)
		if model.menuCursor != 0 {
			t.Errorf("menuCursor = %d, want 0", model.menuCursor)
		}
	})

	t.Run("down at bottom stays at last", func(t *testing.T) {
		m2 := NewModel(factory)
		m2.menuCursor = 1
		newM, _ := m2.Update(tea.KeyMsg{Type: tea.KeyDown})
		model := newM.(Model)
		if model.menuCursor != 1 {
			t.Errorf("menuCursor = %d, want 1", model.menuCursor)
		}
	})
}

func TestModel_MenuSelection(t *testing.T) {
	t.Run("enter selects opencode and loads data", func(t *testing.T) {
		factory := func(backend string) (store.SessionStore, error) {
			if backend != "opencode" {
				t.Errorf("factory called with %q, want opencode", backend)
			}
			return &mockStore{}, nil
		}
		m := NewModel(factory)
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.state != stateLoading {
			t.Errorf("state = %v, want stateLoading", model.state)
		}
		if model.backend != "opencode" {
			t.Errorf("backend = %q, want opencode", model.backend)
		}
		if cmd == nil {
			t.Fatal("expected loadData command")
		}
		msg := cmd()
		if _, ok := msg.(dataLoadedMsg); !ok {
			t.Fatalf("expected dataLoadedMsg, got %T", msg)
		}
	})

	t.Run("factory error transitions to stateError", func(t *testing.T) {
		factory := func(string) (store.SessionStore, error) {
			return nil, errors.New("db not found")
		}
		m := NewModel(factory)
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.state != stateError {
			t.Errorf("state = %v, want stateError", model.state)
		}
		if model.err == nil || model.err.Error() != "db not found" {
			t.Errorf("err = %v, want db not found", model.err)
		}
	})

	t.Run("enter selects claude and transitions to error when not implemented", func(t *testing.T) {
		factory := func(backend string) (store.SessionStore, error) {
			if backend != "claude" {
				t.Errorf("factory called with %q, want claude", backend)
			}
			return nil, errors.New("claude backend not yet implemented")
		}
		m := NewModel(factory)
		m.menuCursor = 1
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.state != stateError {
			t.Errorf("state = %v, want stateError", model.state)
		}
		if model.backend != "" {
			t.Errorf("backend = %q, want empty string", model.backend)
		}
		if model.err == nil || model.err.Error() != "claude backend not yet implemented" {
			t.Errorf("err = %v, want claude backend not yet implemented", model.err)
		}
		if cmd != nil {
			t.Error("expected nil command when factory returns error")
		}
	})
}

func TestModel_MenuQuit(t *testing.T) {
	factory := func(string) (store.SessionStore, error) { return &mockStore{}, nil }
	m := NewModel(factory)

	tests := []struct {
		name string
		key  tea.KeyMsg
	}{
		{"q quits from menu", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}},
		{"ctrl+c quits from menu", tea.KeyMsg{Type: tea.KeyCtrlC}},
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

func TestModel_Update_Quit(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.store = &mockStore{}
	m.state = stateReady

	tests := []struct {
		name string
		key  tea.KeyMsg
	}{
		{"q quits", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}},
		{"ctrl+c quits", tea.KeyMsg{Type: tea.KeyCtrlC}},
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
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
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
	if model.selectedProjectID != "1" {
		t.Errorf("selectedProjectID = %q, want '1'", model.selectedProjectID)
	}
	if model.projectCursor != 0 {
		t.Errorf("projectCursor = %d, want 0", model.projectCursor)
	}
}

func TestModel_Update_DataLoaded_ResetsPage(t *testing.T) {
	mock := &mockStore{}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateLoading
	m.sessionPage = 5

	projects := []store.Project{
		{ID: "1", Name: "Project A"},
	}
	sessions := map[string][]store.Session{
		"1": {{ID: "10", Title: "Session 1"}},
	}

	msg := dataLoadedMsg{projects: projects, sessions: sessions}
	newM, _ := m.Update(msg)
	model := newM.(Model)
	if model.sessionPage != 0 {
		t.Errorf("sessionPage = %d, want 0", model.sessionPage)
	}
}

func TestModel_Update_DataLoadedError(t *testing.T) {
	mock := &mockStore{}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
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

func TestModel_NavigateProjects(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
			{ID: "3", Name: "Project C"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}},
			"2": {{ID: "20", Title: "S2"}},
			"3": {{ID: "30", Title: "S3"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	tests := []struct {
		name              string
		key               tea.KeyMsg
		wantProjectCursor int
		wantProjectID     string
	}{
		{"j moves down", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}, 1, "2"},
		{"down arrow moves down", tea.KeyMsg{Type: tea.KeyDown}, 2, "3"},
		{"k moves up", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}, 1, "2"},
		{"up arrow moves up", tea.KeyMsg{Type: tea.KeyUp}, 0, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newM, _ := m.Update(tt.key)
			model := newM.(Model)
			if model.projectCursor != tt.wantProjectCursor {
				t.Errorf("projectCursor = %d, want %d", model.projectCursor, tt.wantProjectCursor)
			}
			if model.selectedProjectID != tt.wantProjectID {
				t.Errorf("selectedProjectID = %q, want %q", model.selectedProjectID, tt.wantProjectID)
			}
			m = model // carry state for sequential tests
		})
	}
}

func TestModel_NavigateProjects_Bounds(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.selectedProjectID = "1"

	t.Run("cursor does not go below zero", func(t *testing.T) {
		m.projectCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		model := newM.(Model)
		if model.projectCursor != 0 {
			t.Errorf("projectCursor = %d, want 0", model.projectCursor)
		}
	})

	t.Run("cursor does not exceed last project", func(t *testing.T) {
		m.projectCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.projectCursor != 0 {
			t.Errorf("projectCursor = %d, want 0", model.projectCursor)
		}
	})
}

func TestModel_FocusSwitch(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusProjects

	t.Run("l switches to sessions", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
		model := newM.(Model)
		if model.focus != focusSessions {
			t.Errorf("focus = %v, want focusSessions", model.focus)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("h switches back to projects", func(t *testing.T) {
		m.focus = focusSessions
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		model := newM.(Model)
		if model.focus != focusProjects {
			t.Errorf("focus = %v, want focusProjects", model.focus)
		}
	})

	t.Run("Tab switches to sessions", func(t *testing.T) {
		m.focus = focusProjects
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		model := newM.(Model)
		if model.focus != focusSessions {
			t.Errorf("focus = %v, want focusSessions", model.focus)
		}
	})

	t.Run("Shift+Tab switches to projects", func(t *testing.T) {
		m.focus = focusSessions
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
		model := newM.(Model)
		if model.focus != focusProjects {
			t.Errorf("focus = %v, want focusProjects", model.focus)
		}
	})
}

func TestModel_NavigateSessions(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}, {ID: "12", Title: "S3"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions

	tests := []struct {
		name              string
		key               tea.KeyMsg
		wantSessionCursor int
	}{
		{"j moves down", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}, 1},
		{"down arrow moves down", tea.KeyMsg{Type: tea.KeyDown}, 2},
		{"k moves up", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}, 1},
		{"up arrow moves up", tea.KeyMsg{Type: tea.KeyUp}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newM, _ := m.Update(tt.key)
			model := newM.(Model)
			if model.sessionCursor != tt.wantSessionCursor {
				t.Errorf("sessionCursor = %d, want %d", model.sessionCursor, tt.wantSessionCursor)
			}
			m = model
		})
	}
}

func TestModel_NavigateSessions_Bounds(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions

	t.Run("cursor does not go below zero", func(t *testing.T) {
		m.sessionCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		model := newM.(Model)
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("cursor does not exceed last session", func(t *testing.T) {
		m.sessionCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})
}

func TestModel_NavigateSessions_Empty(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 0

	t.Run("j does not move in empty panel", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})
}

func TestModel_ToggleSelection_Paginated(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(12),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionPage = 1
	m.sessionCursor = 0

	t.Run("space selects session on current page", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if !model.selectedSessions["1"]["s10"] {
			t.Error("expected session 's10' to be selected")
		}
	})
}

func TestModel_ToggleSelection(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 1

	t.Run("space selects session", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if !model.selectedSessions["1"]["11"] {
			t.Error("expected session '11' to be selected")
		}
	})

	t.Run("space deselects session", func(t *testing.T) {
		m.selectedSessions = map[string]map[string]bool{"1": {"11": true}}
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if model.selectedSessions["1"]["11"] {
			t.Error("expected session '11' to be deselected")
		}
	})

	t.Run("space in projects does nothing", func(t *testing.T) {
		m.focus = focusProjects
		m.selectedSessions = make(map[string]map[string]bool)
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if len(model.selectedSessions) != 0 {
			t.Error("expected no selections in projects focus")
		}
	})
}

func TestModel_DeleteSingle(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 0

	t.Run("d deletes session at cursor", func(t *testing.T) {
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected no confirmation for single delete")
		}
		if cmd == nil {
			t.Fatal("expected command for delete")
		}
	})

	t.Run("d in projects does nothing", func(t *testing.T) {
		m.focus = focusProjects
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		model := newM.(Model)
		if cmd != nil {
			t.Error("expected nil command in projects focus")
		}
		_ = model
	})
}

func TestModel_DeleteSingle_Paginated(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(12),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionPage = 1
	m.sessionCursor = 0

	t.Run("d deletes first session on current page", func(t *testing.T) {
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected no confirmation for single delete")
		}
		if cmd == nil {
			t.Fatal("expected command for delete")
		}
		msg := cmd()
		_ = msg
		if mock.deletedSession != "s10" {
			t.Errorf("deleted session = %q, want 's10'", mock.deletedSession)
		}
	})
}

func TestModel_BulkDelete(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.selectedSessions = map[string]map[string]bool{"1": {"10": true, "11": true}}

	t.Run("D initiates confirmation", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
		model := newM.(Model)
		if !model.confirmingDelete {
			t.Error("expected confirmingDelete to be true")
		}
		if len(model.deleteTarget) != 2 {
			t.Errorf("expected 2 delete targets, got %d", len(model.deleteTarget))
		}
	})

	t.Run("D with no selection does nothing", func(t *testing.T) {
		m.selectedSessions = make(map[string]map[string]bool)
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected no confirmation when nothing selected")
		}
		_ = model
	})
}

func TestModel_ConfirmDelete(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.confirmingDelete = true
	m.deleteTarget = []string{"10", "11"}

	t.Run("Y confirms delete", func(t *testing.T) {
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected confirmingDelete to be false after confirmation")
		}
		if cmd == nil {
			t.Fatal("expected command for confirmed delete")
		}
	})

	t.Run("N cancels delete", func(t *testing.T) {
		m.confirmingDelete = true
		m.deleteTarget = []string{"10"}
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected confirmingDelete to be false after cancel")
		}
		if len(model.deleteTarget) != 0 {
			t.Error("expected deleteTarget to be cleared")
		}
	})
}

func TestModel_InitiateProjectDelete(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.selectedProjectID = "1"
	m.focus = focusProjects

	t.Run("Shift+D initiates project delete", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
		model := newM.(Model)
		if !model.confirmingDelete {
			t.Error("expected confirmingDelete to be true")
		}
		if len(model.deleteTarget) != 1 || model.deleteTarget[0] != "1" {
			t.Errorf("expected delete target ['1'], got %v", model.deleteTarget)
		}
	})

	t.Run("Shift+D ignored when no projects", func(t *testing.T) {
		m2 := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
		m2.state = stateReady
		m2.allProjects = []store.Project{}
		m2.focus = focusProjects
		newM, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected no confirmation when no projects")
		}
	})
}

func TestModel_ConfirmDelete_Project(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.selectedProjectID = "1"
	m.focus = focusProjects
	m.confirmingDelete = true
	m.deleteTarget = []string{"1"}

	t.Run("Y confirms project delete", func(t *testing.T) {
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected confirmingDelete to be false after confirmation")
		}
		if cmd == nil {
			t.Fatal("expected command for confirmed project delete")
		}
		result := cmd()
		if _, ok := result.(dataLoadedMsg); !ok {
			t.Fatalf("expected dataLoadedMsg, got %T", result)
		}
		if mock.deletedProject != "1" {
			t.Errorf("deleted project = %q, want '1'", mock.deletedProject)
		}
	})
}

func TestModel_ConfirmDelete_SessionsStillWorks(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.confirmingDelete = true
	m.deleteTarget = []string{"10", "11"}
	m.selectedSessions = map[string]map[string]bool{"1": {"10": true, "11": true}}

	t.Run("Y still deletes sessions when confirming bulk delete", func(t *testing.T) {
		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}})
		model := newM.(Model)
		if model.confirmingDelete {
			t.Error("expected confirmingDelete to be false after confirmation")
		}
		if cmd == nil {
			t.Fatal("expected command for confirmed delete")
		}
		result := cmd()
		if _, ok := result.(dataLoadedMsg); !ok {
			t.Fatalf("expected dataLoadedMsg, got %T", result)
		}
		if mock.deletedProject != "" {
			t.Errorf("expected no project delete, got %q", mock.deletedProject)
		}
	})
}

func TestModel_ShiftD_SessionsStillBulkDelete(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.selectedSessions = map[string]map[string]bool{"1": {"10": true}}

	t.Run("Shift+D on sessions still triggers bulk delete", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
		model := newM.(Model)
		if !model.confirmingDelete {
			t.Error("expected confirmingDelete to be true for bulk delete")
		}
		if len(model.deleteTarget) != 1 || model.deleteTarget[0] != "10" {
			t.Errorf("expected delete target ['10'], got %v", model.deleteTarget)
		}
	})
}

func TestModel_WindowSize(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.store = &mockStore{}
	m.state = stateReady

	newM, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	model := newM.(Model)
	if model.width != 100 {
		t.Errorf("width = %d, want 100", model.width)
	}
	if model.height != 30 {
		t.Errorf("height = %d, want 30", model.height)
	}
}

func TestModel_AutoRemoveEmptyProject(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.justDeleted = true

	t.Run("auto-deletes project when justDeleted is true and 0 sessions", func(t *testing.T) {
		msg := dataLoadedMsg{projects: mock.projects, sessions: mock.sessions}
		newM, cmd := m.Update(msg)
		model := newM.(Model)
		if cmd == nil {
			t.Fatal("expected auto-delete command, got nil")
		}
		if model.justDeleted {
			t.Error("expected justDeleted to be cleared")
		}
		// Execute the command
		result := cmd()
		if _, ok := result.(dataLoadedMsg); !ok {
			t.Fatalf("expected dataLoadedMsg from auto-delete, got %T", result)
		}
		if mock.deletedProject != "1" {
			t.Errorf("deleted project = %q, want '1'", mock.deletedProject)
		}
	})

	t.Run("does not auto-delete when justDeleted is false", func(t *testing.T) {
		m.justDeleted = false
		msg := dataLoadedMsg{projects: mock.projects, sessions: mock.sessions}
		newM, cmd := m.Update(msg)
		model := newM.(Model)
		if cmd != nil {
			t.Error("expected nil command when justDeleted is false")
		}
		_ = model
	})

	t.Run("does not auto-delete when sessions still exist", func(t *testing.T) {
		mockWithSessions := &mockStore{
			projects: []store.Project{
				{ID: "1", Name: "Project A"},
			},
			sessions: map[string][]store.Session{
				"1": {{ID: "10", Title: "S1"}},
			},
		}
		m2 := NewModel(func(string) (store.SessionStore, error) { return mockWithSessions, nil })
		m2.state = stateReady
		m2.allProjects = mockWithSessions.projects
		m2.allSessions = mockWithSessions.sessions
		m2.selectedProjectID = "1"
		m2.justDeleted = true

		msg := dataLoadedMsg{projects: mockWithSessions.projects, sessions: mockWithSessions.sessions}
		newM, cmd := m2.Update(msg)
		model := newM.(Model)
		if cmd != nil {
			t.Error("expected nil command when sessions still exist")
		}
		_ = model
	})
}

func TestModel_HelperMethods(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.projectCursor = 0

	t.Run("currentProject returns correct project", func(t *testing.T) {
		p := m.currentProject()
		if p == nil {
			t.Fatal("expected project, got nil")
		}
		if p.Name != "Project A" {
			t.Errorf("name = %q, want 'Project A'", p.Name)
		}
	})

	t.Run("currentSessions returns correct sessions", func(t *testing.T) {
		sessions := m.currentSessions()
		if len(sessions) != 1 {
			t.Fatalf("expected 1 session, got %d", len(sessions))
		}
		if sessions[0].ID != "10" {
			t.Errorf("id = %q, want '10'", sessions[0].ID)
		}
	})

	t.Run("toggleSelection toggles session", func(t *testing.T) {
		m.sessionCursor = 0
		m.selectedSessions = make(map[string]map[string]bool)
		m.toggleSelection()
		if !m.selectedSessions["1"]["10"] {
			t.Error("expected session '10' to be selected")
		}
		m.toggleSelection()
		if m.selectedSessions["1"]["10"] {
			t.Error("expected session '10' to be deselected")
		}
	})

	t.Run("clearSelection clears all", func(t *testing.T) {
		m.selectedSessions = map[string]map[string]bool{"1": {"10": true}}
		m.clearSelection()
		if len(m.selectedSessions["1"]) != 0 {
			t.Error("expected empty selection for project 1")
		}
	})

	t.Run("clearSelection clears all", func(t *testing.T) {
	m.selectedSessions = map[string]map[string]bool{"1": {"10": true}}
		m.clearSelection()
		if len(m.selectedSessions) != 0 {
			t.Error("expected empty selection")
		}
	})
}

func TestModel_CurrentPageSessions(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(15),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	t.Run("page 0 returns first 10 sessions", func(t *testing.T) {
		m.sessionPage = 0
		sessions := m.currentPageSessions()
		if len(sessions) != 10 {
			t.Errorf("expected 10 sessions, got %d", len(sessions))
		}
		if sessions[0].ID != "s0" {
			t.Errorf("first session id = %q, want 's0'", sessions[0].ID)
		}
	})

	t.Run("page 1 returns remaining 5 sessions", func(t *testing.T) {
		m.sessionPage = 1
		sessions := m.currentPageSessions()
		if len(sessions) != 5 {
			t.Errorf("expected 5 sessions, got %d", len(sessions))
		}
		if sessions[0].ID != "s10" {
			t.Errorf("first session id = %q, want 's10'", sessions[0].ID)
		}
	})

	t.Run("page beyond last returns empty", func(t *testing.T) {
		m.sessionPage = 5
		sessions := m.currentPageSessions()
		if len(sessions) != 0 {
			t.Errorf("expected 0 sessions, got %d", len(sessions))
		}
	})

	t.Run("empty project returns empty", func(t *testing.T) {
		m.allSessions = map[string][]store.Session{"1": {}}
		m.sessionPage = 0
		sessions := m.currentPageSessions()
		if len(sessions) != 0 {
			t.Errorf("expected 0 sessions, got %d", len(sessions))
		}
	})

	t.Run("exactly 10 sessions on page 0 returns 10", func(t *testing.T) {
		m.allSessions = map[string][]store.Session{"1": makeSessions(10)}
		m.sessionPage = 0
		sessions := m.currentPageSessions()
		if len(sessions) != 10 {
			t.Errorf("expected 10 sessions, got %d", len(sessions))
		}
	})
}

func TestModel_TotalPages(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(25),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	if got, want := m.totalPages(), 3; got != want {
		t.Errorf("totalPages() = %d, want %d", got, want)
	}

	// Empty project
	m.allSessions = map[string][]store.Session{"1": {}}
	if got, want := m.totalPages(), 0; got != want {
		t.Errorf("totalPages() for empty = %d, want %d", got, want)
	}

	// Exactly 10 sessions = 1 page
	m.allSessions = map[string][]store.Session{"1": makeSessions(10)}
	if got, want := m.totalPages(), 1; got != want {
		t.Errorf("totalPages() for 10 = %d, want %d", got, want)
	}

	// Exactly 11 sessions = 2 pages
	m.allSessions = map[string][]store.Session{"1": makeSessions(11)}
	if got, want := m.totalPages(), 2; got != want {
		t.Errorf("totalPages() for 11 = %d, want %d", got, want)
	}
}

func makeSessions(n int) []store.Session {
	sessions := make([]store.Session, n)
	for i := 0; i < n; i++ {
		sessions[i] = store.Session{
			ID:    fmt.Sprintf("s%d", i),
			Title: fmt.Sprintf("Session %d", i),
		}
	}
	return sessions
}

func TestModel_NextPage(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(25),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionPage = 0
	m.sessionCursor = 3

	t.Run("n advances page and resets cursor", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
		model := newM.(Model)
		if model.sessionPage != 1 {
			t.Errorf("sessionPage = %d, want 1", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("n at last page does nothing", func(t *testing.T) {
		m.sessionPage = 2
		m.sessionCursor = 1
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
		model := newM.(Model)
		if model.sessionPage != 2 {
			t.Errorf("sessionPage = %d, want 2", model.sessionPage)
		}
		if model.sessionCursor != 1 {
			t.Errorf("sessionCursor = %d, want 1", model.sessionCursor)
		}
	})

	t.Run("n in projects focus does nothing", func(t *testing.T) {
		m.focus = focusProjects
		m.sessionPage = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
	})

	t.Run("n with single page does nothing", func(t *testing.T) {
		m.allSessions = map[string][]store.Session{"1": makeSessions(5)}
		m.focus = focusSessions
		m.sessionPage = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
	})
}

func TestModel_PrevPage(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(25),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionPage = 1
	m.sessionCursor = 3

	t.Run("p goes back page and resets cursor", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("p at first page does nothing", func(t *testing.T) {
		m.sessionPage = 0
		m.sessionCursor = 1
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 1 {
			t.Errorf("sessionCursor = %d, want 1", model.sessionCursor)
		}
	})

	t.Run("p in projects focus does nothing", func(t *testing.T) {
		m.focus = focusProjects
		m.sessionPage = 1
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		model := newM.(Model)
		if model.sessionPage != 1 {
			t.Errorf("sessionPage = %d, want 1", model.sessionPage)
		}
	})
}

func TestModel_NavigateSessions_PaginatedBounds(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(12),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionPage = 1
	m.sessionCursor = 0

	t.Run("j moves within page bounds on last page", func(t *testing.T) {
		// Page 1 has 2 sessions (indices 0, 1)
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.sessionCursor != 1 {
			t.Errorf("sessionCursor = %d, want 1", model.sessionCursor)
		}
		// Try to go past last item on page
		newM, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model = newM.(Model)
		if model.sessionCursor != 1 {
			t.Errorf("sessionCursor = %d, want 1", model.sessionCursor)
		}
	})

	t.Run("k stays at 0 on page", func(t *testing.T) {
		m.sessionCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		model := newM.(Model)
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})
}

func TestModel_PageResetOnProjectSwitch(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(25),
			"2": makeSessions(5),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusProjects
	m.projectCursor = 0
	m.sessionPage = 2
	m.sessionCursor = 3

	t.Run("j resets page on project switch", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("Enter resets page on project select", func(t *testing.T) {
		m.sessionPage = 2
		m.sessionCursor = 3
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})
}

func TestModel_PageResetOnFocusSwitch(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": makeSessions(25),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusProjects
	m.sessionPage = 2
	m.sessionCursor = 3

	t.Run("l resets page when switching to sessions", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})

	t.Run("Tab resets page when switching to sessions", func(t *testing.T) {
		m.sessionPage = 2
		m.sessionCursor = 3
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		model := newM.(Model)
		if model.sessionPage != 0 {
			t.Errorf("sessionPage = %d, want 0", model.sessionPage)
		}
		if model.sessionCursor != 0 {
			t.Errorf("sessionCursor = %d, want 0", model.sessionCursor)
		}
	})
}

func TestModel_SelectionPerProject(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}, {ID: "11", Title: "S2"}},
			"2": {{ID: "20", Title: "S3"}, {ID: "21", Title: "S4"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 0

	t.Run("select session in project A", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if !model.selectedSessions["1"]["10"] {
			t.Error("expected session '10' to be selected in project 1")
		}
		m = model
	})

	t.Run("navigate to project B preserves A selection", func(t *testing.T) {
		m.focus = focusProjects
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		if model.selectedProjectID != "2" {
			t.Errorf("selectedProjectID = %q, want '2'", model.selectedProjectID)
		}
		if !model.selectedSessions["1"]["10"] {
			t.Error("expected project A session '10' to still be selected")
		}
		m = model
	})

	t.Run("select session in project B", func(t *testing.T) {
		m.focus = focusSessions
		m.sessionCursor = 0
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if !model.selectedSessions["2"]["20"] {
			t.Error("expected session '20' to be selected in project 2")
		}
		if !model.selectedSessions["1"]["10"] {
			t.Error("expected project A session '10' to still be selected")
		}
		m = model
	})

	t.Run("navigate back to project A shows preserved selection", func(t *testing.T) {
		m.focus = focusProjects
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		model := newM.(Model)
		if model.selectedProjectID != "1" {
			t.Errorf("selectedProjectID = %q, want '1'", model.selectedProjectID)
		}
		if !model.selectedSessions["1"]["10"] {
			t.Error("expected project A session '10' to still be selected")
		}
		if !model.selectedSessions["2"]["20"] {
			t.Error("expected project B session '20' to still be selected")
		}
	})
}

func TestModel_SameSessionIDDifferentProjects(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
			{ID: "2", Name: "Project B"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "x", Title: "Session X in A"}},
			"2": {{ID: "x", Title: "Session X in B"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 0

	t.Run("select session 'x' in project A", func(t *testing.T) {
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		model := newM.(Model)
		if !model.selectedSessions["1"]["x"] {
			t.Error("expected session 'x' to be selected in project 1")
		}
		if model.selectedSessions["2"]["x"] {
			t.Error("expected session 'x' NOT to be selected in project 2")
		}
		m = model
	})

	t.Run("toggle session 'x' in project B does not affect A", func(t *testing.T) {
		m.focus = focusProjects
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		model := newM.(Model)
		model.focus = focusSessions
		model.sessionCursor = 0
		newM, _ = model.Update(tea.KeyMsg{Type: tea.KeySpace})
		model = newM.(Model)
		if !model.selectedSessions["2"]["x"] {
			t.Error("expected session 'x' to be selected in project 2")
		}
		if !model.selectedSessions["1"]["x"] {
			t.Error("expected session 'x' to still be selected in project 1")
		}
	})
}

func TestModel_SelectProjectClearsOnReSelect(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
		sessions: map[string][]store.Session{
			"1": {{ID: "10", Title: "S1"}},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.sessionCursor = 0
	m.selectedSessions = map[string]map[string]bool{"1": {"10": true}}

	t.Run("re-selecting same project clears selections", func(t *testing.T) {
		m.focus = focusProjects
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		model := newM.(Model)
		if model.selectedSessions["1"] != nil && len(model.selectedSessions["1"]) > 0 {
			t.Error("expected project 1 selections to be cleared on re-select")
		}
	})
}
