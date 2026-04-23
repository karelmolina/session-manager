package tui

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/karelmolina/session-manager/internal/store"
)

var updateGolden = flag.Bool("update-golden", false, "update golden files")

func TestView_Loading(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.state = stateLoading
	assertGolden(t, "loading", m.View())
}

func TestView_Menu(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.width = 80
	m.height = 24
	assertGolden(t, "menu", m.View())
}

func TestView_Empty(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.store = &mockStore{}
	m.state = stateReady
	m.allProjects = []store.Project{}
	m.width = 80
	m.height = 24
	assertGolden(t, "empty", m.View())
}

func TestView_Populated(t *testing.T) {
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
	m.focus = focusProjects
	m.width = 80
	m.height = 24
	assertGolden(t, "populated", m.View())
}

func TestView_PopulatedWithColors(t *testing.T) {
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
	m.focus = focusProjects
	m.width = 80
	m.height = 24
	assertGolden(t, "populated_with_colors", m.View())
}

func TestView_Error(t *testing.T) {
	m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
	m.state = stateError
	m.err = errors.New("database connection failed")
	assertGolden(t, "error", m.View())
}

func TestView_FocusSessions(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 2},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session 1", MessageCount: 5},
			},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.width = 80
	m.height = 24
	assertGolden(t, "focus_sessions", m.View())
}

func TestView_SelectedSessions(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 2},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session 1", MessageCount: 5},
				{ID: "11", Title: "Session 2", MessageCount: 3},
			},
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.selectedSessions = map[string]map[string]bool{"1": {"11": true}}
	m.width = 80
	m.height = 24
	assertGolden(t, "selected_sessions", m.View())
}

func TestView_FooterHelpText(t *testing.T) {
	t.Run("projects focus shows project delete hint", func(t *testing.T) {
		m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
		m.state = stateReady
		m.width = 80
		m.height = 24
		m.focus = focusProjects
		view := m.View()
		if !strings.Contains(view, "Shift+D: delete project") {
			t.Error("footer missing Shift+D: delete project hint in projects focus")
		}
		if strings.Contains(view, "D: bulk delete") {
			t.Error("footer should not show D: bulk delete in projects focus")
		}
	})

	t.Run("sessions focus shows bulk delete hint", func(t *testing.T) {
		m := NewModel(func(string) (store.SessionStore, error) { return &mockStore{}, nil })
		m.state = stateReady
		m.width = 80
		m.height = 24
		m.focus = focusSessions
		view := m.View()
		if !strings.Contains(view, "D: bulk delete") {
			t.Error("footer missing D: bulk delete hint in sessions focus")
		}
	})
}

func TestView_ConfirmingDelete(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 2},
		},
		sessions: map[string][]store.Session{
			"1": {
				{ID: "10", Title: "Session 1", MessageCount: 5},
				{ID: "11", Title: "Session 2", MessageCount: 3},
			},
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
	m.width = 80
	m.height = 24
	assertGolden(t, "confirming_delete", m.View())
}

func TestView_Paginated(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 12},
		},
		sessions: map[string][]store.Session{
			"1": makeViewSessions(12),
		},
	}
	m := NewModel(func(string) (store.SessionStore, error) { return mock, nil })
	m.store = mock
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.selectedProjectID = "1"
	m.focus = focusSessions
	m.width = 80
	m.height = 24
	assertGolden(t, "paginated", m.View())
}

func TestView_Paginated_Page2(t *testing.T) {
	mock := &mockStore{
		projects: []store.Project{
			{ID: "1", Name: "Project A", SessionCount: 12},
		},
		sessions: map[string][]store.Session{
			"1": makeViewSessions(12),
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
	m.width = 80
	m.height = 24
	assertGolden(t, "paginated_page2", m.View())
}

func makeViewSessions(n int) []store.Session {
	sessions := make([]store.Session, n)
	for i := 0; i < n; i++ {
		sessions[i] = store.Session{
			ID:           fmt.Sprintf("s%d", i),
			Title:        fmt.Sprintf("Session %d", i),
			MessageCount: i + 1,
		}
	}
	return sessions
}

func TestProjectColor_Stable(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"same name same color", "Project A"},
		{"different name different color likely", "Project B"},
		{"another project", "Project C"},
	}

	c1 := projectColor("Project A")
	c2 := projectColor("Project A")
	if c1 != c2 {
		t.Errorf("projectColor('Project A') = %v vs %v, want same", c1, c2)
	}

	colors := make(map[lipgloss.Color]bool)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := projectColor(tt.input)
			colors[c] = true
		})
	}
	if len(colors) < 2 {
		t.Errorf("expected at least 2 different colors for 3 different names, got %d", len(colors))
	}
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	goldenPath := filepath.Join("testdata", name+".golden")

	if *updateGolden {
		if err := os.WriteFile(goldenPath, []byte(got), 0644); err != nil {
			t.Fatalf("writing golden file: %v", err)
		}
		return
	}

	wantBytes, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("reading golden file %q: %v", goldenPath, err)
	}

	if got != string(wantBytes) {
		t.Errorf("view output mismatch for %q\ngot:\n%s\nwant:\n%s", name, got, string(wantBytes))
	}
}
