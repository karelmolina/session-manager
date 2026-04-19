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

	m := NewModel(mock)
	// Simulate data already loaded for teatest
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.rebuildItems()

	tm := teatest.NewTestModel(t, m)

	// Navigate down to second project
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})

	// Expand project
	tm.Send(tea.KeyMsg{Type: tea.KeyEnter})

	// Navigate down into session
	tm.Send(tea.KeyMsg{Type: tea.KeyDown})

	// Quit
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})

	// Wait for completion with timeout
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

	// After navigation: cursor should be at session item (index 2)
	// items: Project A (0), Project B (1), Session 3 (2)
	if model.cursor != 2 {
		t.Errorf("final cursor = %d, want 2", model.cursor)
	}

	// Project B should be expanded
	if !model.expanded["2"] {
		t.Error("expected Project B to be expanded")
	}
}

func TestTeatest_LoadAndQuit(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A"},
		},
	}

	m := NewModel(mock)
	// Pre-load data
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.rebuildItems()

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

	m := NewModel(mock)
	tm := teatest.NewTestModel(t, m)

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
