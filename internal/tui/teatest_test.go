package tui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"github.com/karelmolina/session-manager/internal/store"
)

func TestTeatest_Flow(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 2},
			{ID: "2", Name: "Project B", SessionCount: 1},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session 1", MessageCount: 5},
				{ID: "11", Title: "Session 2", MessageCount: 3},
			},
			"2": {
				{ID: "20", Title: "Session 3", MessageCount: 1},
			},
		},
	}

	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	tm := teatest.NewTestModel(t, m)

	// Wait for any async initialization
	time.Sleep(50 * time.Millisecond)

	// Navigate down to second project
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})

	// Switch focus to sessions
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})

	// Select session
	tm.Send(tea.KeyMsg{Type: tea.KeySpace})

	// Quit
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})

	if err := tm.Quit(); err != nil {
		t.Fatalf("teatest quit error: %v", err)
	}

	finalModel := tm.FinalModel(t)
	model, ok := finalModel.(Model)
	if !ok {
		t.Fatalf("final model is %T, want Model", finalModel)
	}

	if model.state != stateReady {
		t.Errorf("final state = %v, want stateReady", model.state)
	}

	if model.projectCursor != 1 {
		t.Errorf("final projectCursor = %d, want 1", model.projectCursor)
	}

	if model.focus != focusSessions {
		t.Errorf("final focus = %v, want focusSessions", model.focus)
	}

	if !model.selectedSessions["2"]["20"] {
		t.Errorf("expected session '20' to be selected in project 2, got %v", model.selectedSessions)
	}
}

func TestTeatest_LoadAndQuit(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}

	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	tm := teatest.NewTestModel(t, m)

	// Just quit immediately
	tm.Send(tea.KeyMsg{Type: tea.KeyCtrlC})

	if err := tm.Quit(); err != nil {
		t.Fatalf("teatest quit error: %v", err)
	}

	finalModel := tm.FinalModel(t)
	if _, ok := finalModel.(Model); !ok {
		t.Fatalf("final model is %T, want Model", finalModel)
	}
}

func TestTeatest_InitLoadsData(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}

	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	tm := teatest.NewTestModel(t, m)

	// Send Enter to select opencode from the menu
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})

	// Wait a bit for async load
	time.Sleep(100 * time.Millisecond)

	// Quit
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})

	if err := tm.Quit(); err != nil {
		t.Fatalf("teatest quit error: %v", err)
	}

	finalModel := tm.FinalModel(t)
	model, ok := finalModel.(Model)
	if !ok {
		t.Fatalf("final model is %T, want Model", finalModel)
	}

	if model.state != stateReady {
		t.Errorf("final state = %v, want stateReady", model.state)
	}
	if len(model.allProjects) != 1 {
		t.Errorf("expected 1 project, got %d", len(model.allProjects))
	}
}

func TestTeatest_PerProjectSelectionPersistence(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 2},
			{ID: "2", Name: "Project B", SessionCount: 2},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session A1", MessageCount: 5},
				{ID: "11", Title: "Session A2", MessageCount: 3},
			},
			"2": {
				{ID: "20", Title: "Session B1", MessageCount: 1},
				{ID: "21", Title: "Session B2", MessageCount: 2},
			},
		},
	}

	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"

	tm := teatest.NewTestModel(t, m)

	// Wait for any async initialization
	time.Sleep(50 * time.Millisecond)

	// Switch to sessions panel (Project A)
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})

	// Select first session in Project A (session "10")
	tm.Send(tea.KeyMsg{Type: tea.KeySpace})

	// Move down and select second session in Project A (session "11")
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	tm.Send(tea.KeyMsg{Type: tea.KeySpace})

	// Switch back to projects panel
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})

	// Navigate to Project B
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})

	// Switch to sessions panel (Project B)
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})

	// Select first session in Project B (session "20")
	tm.Send(tea.KeyMsg{Type: tea.KeySpace})

	// Switch back to projects panel
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})

	// Navigate back to Project A
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})

	// Switch to sessions panel (Project A) - verify selections are preserved
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})

	// Quit
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})

	if err := tm.Quit(); err != nil {
		t.Fatalf("teatest quit error: %v", err)
	}

	finalModel := tm.FinalModel(t)
	model, ok := finalModel.(Model)
	if !ok {
		t.Fatalf("final model is %T, want Model", finalModel)
	}

	// Verify we ended on Project A
	if model.selectedProjectID != "1" {
		t.Errorf("selectedProjectID = %q, want '1'", model.selectedProjectID)
	}

	// Verify Project A's selections are preserved (sessions "10" and "11")
	if !model.selectedSessions["1"]["10"] {
		t.Error("expected session '10' in project 1 to be selected")
	}
	if !model.selectedSessions["1"]["11"] {
		t.Error("expected session '11' in project 1 to be selected")
	}

	// Verify Project B's selections are preserved (session "20")
	if !model.selectedSessions["2"]["20"] {
		t.Error("expected session '20' in project 2 to be selected")
	}

	// Verify Project B's session "21" is NOT selected
	if model.selectedSessions["2"]["21"] {
		t.Error("expected session '21' in project 2 NOT to be selected")
	}
}
