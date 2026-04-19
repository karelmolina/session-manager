package store

import "time"

// SessionStore abstracts all database access for sessions.
type SessionStore interface {
	ListProjects() ([]Project, error)
	ListSessions(projectID int64) ([]Session, error)
	Close() error
}

// Project represents an opencode project with aggregated session count.
type Project struct {
	ID           int64
	Name         string
	Worktree     string
	SessionCount int
}

// Session represents an opencode session with message count.
type Session struct {
	ID           int64
	Title        string
	TimeCreated  time.Time
	TimeUpdated  time.Time
	MessageCount int
}
