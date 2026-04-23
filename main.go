package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karelmolina/session-manager/internal/store"
	"github.com/karelmolina/session-manager/internal/tui"
)

func main() {
	defaultDBPath := filepath.Join(os.Getenv("HOME"), ".local", "share", "opencode", "opencode.db")

	dbPath := flag.String("db-path", defaultDBPath, "path to the opencode SQLite database")
	flag.Parse()

	storeFactory := func(backend string) (store.SessionStore, error) {
		switch backend {
		case "opencode":
			return store.New(*dbPath)
		case "claude":
			return nil, fmt.Errorf("claude backend is not yet implemented")
		default:
			return nil, fmt.Errorf("unsupported backend: %s", backend)
		}
	}

	m := tui.NewModel(storeFactory)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
