package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

var ErrDatabaseNotFound = errors.New("database not found")

type SQLiteStore struct {
	db *sql.DB
}

func New(dbPath string) (*SQLiteStore, error) {
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil, ErrDatabaseNotFound
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Validate schema: check required tables exist
	requiredTables := []string{"project", "session", "message"}
	for _, table := range requiredTables {
		var name string
		err := db.QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&name)
		if err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("schema validation failed: missing table %q", table)
		}
	}

	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) ListProjects() ([]Project, error) {
	rows, err := s.db.Query(`
		SELECT
			p.id,
			p.name,
			p.worktree,
			COUNT(s.id) as session_count
		FROM project p
		LEFT JOIN session s ON s.project_id = p.id
		GROUP BY p.id
		ORDER BY p.time_updated DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("querying projects: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		var name sql.NullString
		var worktree sql.NullString
		if err := rows.Scan(&p.ID, &name, &worktree, &p.SessionCount); err != nil {
			return nil, fmt.Errorf("scanning project: %w", err)
		}
		if name.Valid {
			p.Name = name.String
		}
		if worktree.Valid {
			p.Worktree = worktree.String
		}
		projects = append(projects, p)
	}

	return projects, rows.Err()
}

func (s *SQLiteStore) ListSessions(projectID string) ([]Session, error) {
	rows, err := s.db.Query(`
		SELECT
			s.id,
			COALESCE(s.title, '') as title,
			s.time_created,
			s.time_updated,
			COUNT(m.id) as message_count
		FROM session s
		LEFT JOIN message m ON m.session_id = s.id
		WHERE s.project_id = ?
		GROUP BY s.id
		ORDER BY s.time_updated DESC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("querying sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sess Session
		var createdUnix, updatedUnix int64
		if err := rows.Scan(&sess.ID, &sess.Title, &createdUnix, &updatedUnix, &sess.MessageCount); err != nil {
			return nil, fmt.Errorf("scanning session: %w", err)
		}
		sess.TimeCreated = time.Unix(createdUnix, 0)
		sess.TimeUpdated = time.Unix(updatedUnix, 0)
		sessions = append(sessions, sess)
	}

	return sessions, rows.Err()
}

func (s *SQLiteStore) DeleteSession(id string) error {
	_, err := s.db.Exec("DELETE FROM session WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}

func (s *SQLiteStore) DeleteProject(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM session WHERE project_id = ?", id); err != nil {
		return fmt.Errorf("deleting sessions: %w", err)
	}
	if _, err := tx.Exec("DELETE FROM project WHERE id = ?", id); err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}
	return tx.Commit()
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
