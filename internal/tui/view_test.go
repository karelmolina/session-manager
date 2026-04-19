package tui

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/karelmolina/session-manager/internal/store"
)

var updateGolden = flag.Bool("update-golden", false, "update golden files")

func TestView_Loading(t *testing.T) {
	m := NewModel(&mockStore{})
	m.state = stateLoading
	assertGolden(t, "loading", m.View())
}

func TestView_Empty(t *testing.T) {
	m := NewModel(&mockStore{})
	m.state = stateReady
	m.allProjects = []store.Project{}
	m.rebuildItems()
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
	m := NewModel(mock)
	m.state = stateReady
	m.allProjects = mock.projects
	m.allSessions = mock.sessions
	m.expanded["1"] = true
	m.rebuildItems()
	assertGolden(t, "populated", m.View())
}

func TestView_Error(t *testing.T) {
	m := NewModel(&mockStore{})
	m.state = stateError
	m.err = errors.New("database connection failed")
	assertGolden(t, "error", m.View())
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
