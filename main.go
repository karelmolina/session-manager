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

	s, err := store.New(*dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer s.Close()

	m := tui.NewModel(s)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
