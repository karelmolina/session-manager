package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

// setupTestDB creates an in-memory SQLite database with the opencode schema and returns it.
func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("opening test db: %v", err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("enabling foreign keys: %v", err)
	}

	schema := `
		CREATE TABLE project (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			worktree TEXT NOT NULL,
			time_updated INTEGER NOT NULL
		);
		CREATE TABLE session (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL REFERENCES project(id),
			title TEXT NOT NULL,
			time_created INTEGER NOT NULL,
			time_updated INTEGER NOT NULL
		);
		CREATE TABLE message (
			id INTEGER PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES session(id) ON DELETE CASCADE,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			time_created INTEGER NOT NULL
		);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("creating schema: %v", err)
	}
	return db
}

func TestNew_MissingDB(t *testing.T) {
	_, err := New("/nonexistent/path/opencode.db")
	if err == nil {
		t.Fatal("expected error for missing database, got nil")
	}
	if !errors.Is(err, ErrDatabaseNotFound) {
		t.Fatalf("expected ErrDatabaseNotFound, got %v", err)
	}
}

func TestNew_ValidDB(t *testing.T) {
	// Create a temp file with valid schema
	tmpFile := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", tmpFile)
	if err != nil {
		t.Fatalf("opening temp db: %v", err)
	}

	schema := `
		CREATE TABLE project (id TEXT PRIMARY KEY, name TEXT, worktree TEXT, time_updated INTEGER);
		CREATE TABLE session (id TEXT PRIMARY KEY, project_id TEXT, title TEXT, time_created INTEGER, time_updated INTEGER);
		CREATE TABLE message (id INTEGER PRIMARY KEY, session_id TEXT, role TEXT, content TEXT, time_created INTEGER);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("creating schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("closing temp db: %v", err)
	}

	store, err := New(tmpFile)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if store == nil {
		t.Fatal("New() returned nil store")
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestNew_InvalidSchema(t *testing.T) {
	// Create a temp file with only partial schema
	tmpFile := filepath.Join(t.TempDir(), "badschema.db")
	db, err := sql.Open("sqlite", tmpFile)
	if err != nil {
		t.Fatalf("opening temp db: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE project (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("creating partial schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("closing temp db: %v", err)
	}

	_, err = New(tmpFile)
	if err == nil {
		t.Fatal("expected error for invalid schema, got nil")
	}
}

func TestSQLiteStore_ListProjects(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*sql.DB)
		want    []Project
		wantErr bool
	}{
		{
			name:  "empty database",
			setup: func(db *sql.DB) {},
			want:  []Project{},
		},
		{
			name: "single project with no sessions",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'MyProject', '/home/user/project', 1000)`)
			},
			want: []Project{
				{ID: "1", Name: "MyProject", Worktree: "/home/user/project", SessionCount: 0},
			},
		},
		{
			name: "multiple projects ordered by time_updated desc",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'OldProject', '/old', 1000)`)
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('2', 'NewProject', '/new', 2000)`)
				// Add sessions
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('1', '2', 'Session A', 500, 1500)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('2', '2', 'Session B', 600, 1600)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('3', '1', 'Session C', 700, 1700)`)
				// Add messages
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (1, '1', 'user', 'hello', 100)`)
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (2, '1', 'assistant', 'hi', 200)`)
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (3, '2', 'user', 'hey', 300)`)
			},
			want: []Project{
				{ID: "2", Name: "NewProject", Worktree: "/new", SessionCount: 2},
				{ID: "1", Name: "OldProject", Worktree: "/old", SessionCount: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			tt.setup(db)

			store := &SQLiteStore{db: db}
			got, err := store.ListProjects()
			if (err != nil) != tt.wantErr {
				t.Fatalf("ListProjects() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("ListProjects() got %d projects, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].ID != tt.want[i].ID {
					t.Errorf("project[%d].ID = %s, want %s", i, got[i].ID, tt.want[i].ID)
				}
				if got[i].Name != tt.want[i].Name {
					t.Errorf("project[%d].Name = %q, want %q", i, got[i].Name, tt.want[i].Name)
				}
				if got[i].Worktree != tt.want[i].Worktree {
					t.Errorf("project[%d].Worktree = %q, want %q", i, got[i].Worktree, tt.want[i].Worktree)
				}
				if got[i].SessionCount != tt.want[i].SessionCount {
					t.Errorf("project[%d].SessionCount = %d, want %d", i, got[i].SessionCount, tt.want[i].SessionCount)
				}
			}
		})
	}
}

func TestSQLiteStore_ListSessions(t *testing.T) {
	tests := []struct {
		name      string
		projectID string
		setup     func(*sql.DB)
		want      []Session
		wantErr   bool
	}{
		{
			name:      "no sessions for project",
			projectID: "1",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
			},
			want: []Session{},
		},
		{
			name:      "sessions ordered by time_updated desc",
			projectID: "1",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('1', '1', 'Old Session', 100, 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('2', '1', 'New Session', 200, 2000)`)
				// Messages for session 2
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (1, '2', 'user', 'msg1', 100)`)
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (2, '2', 'user', 'msg2', 200)`)
				// Messages for session 1
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (3, '1', 'user', 'msg3', 300)`)
			},
			want: []Session{
				{ID: "2", Title: "New Session", TimeCreated: time.Unix(200, 0), TimeUpdated: time.Unix(2000, 0), MessageCount: 2},
				{ID: "1", Title: "Old Session", TimeCreated: time.Unix(100, 0), TimeUpdated: time.Unix(1000, 0), MessageCount: 1},
			},
		},
		{
			name:      "only sessions for specific project",
			projectID: "1",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj1', '/p1', 1000)`)
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('2', 'Proj2', '/p2', 2000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('1', '1', 'S1', 100, 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('2', '2', 'S2', 200, 2000)`)
			},
			want: []Session{
				{ID: "1", Title: "S1", TimeCreated: time.Unix(100, 0), TimeUpdated: time.Unix(1000, 0), MessageCount: 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			tt.setup(db)

			store := &SQLiteStore{db: db}
			got, err := store.ListSessions(tt.projectID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ListSessions(%s) error = %v, wantErr %v", tt.projectID, err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("ListSessions(%s) got %d sessions, want %d", tt.projectID, len(got), len(tt.want))
			}
			for i := range got {
				if got[i].ID != tt.want[i].ID {
					t.Errorf("session[%d].ID = %s, want %s", i, got[i].ID, tt.want[i].ID)
				}
				if got[i].Title != tt.want[i].Title {
					t.Errorf("session[%d].Title = %q, want %q", i, got[i].Title, tt.want[i].Title)
				}
				if !got[i].TimeCreated.Equal(tt.want[i].TimeCreated) {
					t.Errorf("session[%d].TimeCreated = %v, want %v", i, got[i].TimeCreated, tt.want[i].TimeCreated)
				}
				if !got[i].TimeUpdated.Equal(tt.want[i].TimeUpdated) {
					t.Errorf("session[%d].TimeUpdated = %v, want %v", i, got[i].TimeUpdated, tt.want[i].TimeUpdated)
				}
				if got[i].MessageCount != tt.want[i].MessageCount {
					t.Errorf("session[%d].MessageCount = %d, want %d", i, got[i].MessageCount, tt.want[i].MessageCount)
				}
			}
		})
	}
}

func TestSQLiteStore_DeleteSession(t *testing.T) {
	tests := []struct {
		name           string
		setup          func(*sql.DB)
		deleteID       string
		wantErr        bool
		wantTotalCount int
	}{
		{
			name: "delete existing session",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('10', '1', 'S1', 100, 1000)`)
			},
			deleteID:       "10",
			wantErr:        false,
			wantTotalCount: 0,
		},
		{
			name: "delete non-existing session returns no error",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('10', '1', 'S1', 100, 1000)`)
			},
			deleteID:       "99",
			wantErr:        false,
			wantTotalCount: 1,
		},
		{
			name: "delete session removes associated messages via cascade",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('10', '1', 'S1', 100, 1000)`)
				db.Exec(`INSERT INTO message (id, session_id, role, content, time_created) VALUES (1, '10', 'user', 'hello', 100)`)
			},
			deleteID:       "10",
			wantErr:        false,
			wantTotalCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			tt.setup(db)

			store := &SQLiteStore{db: db}
			err := store.DeleteSession(tt.deleteID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("DeleteSession(%s) error = %v, wantErr %v", tt.deleteID, err, tt.wantErr)
			}

			var count int
			if err := db.QueryRow("SELECT COUNT(*) FROM session").Scan(&count); err != nil {
				t.Fatalf("counting sessions: %v", err)
			}
			if count != tt.wantTotalCount {
				t.Errorf("session total count = %d, want %d", count, tt.wantTotalCount)
			}

			var msgCount int
			if err := db.QueryRow("SELECT COUNT(*) FROM message WHERE session_id = ?", tt.deleteID).Scan(&msgCount); err != nil {
				t.Fatalf("counting messages: %v", err)
			}
			if msgCount != 0 {
				t.Errorf("message count for deleted session = %d, want 0", msgCount)
			}
		})
	}
}

func TestSQLiteStore_DeleteProject(t *testing.T) {
	tests := []struct {
		name             string
		setup            func(*sql.DB)
		deleteID         string
		wantErr          bool
		wantProjectCount int
		wantSessionCount int
	}{
		{
			name: "delete project removes project and its sessions",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('10', '1', 'S1', 100, 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('11', '1', 'S2', 200, 2000)`)
			},
			deleteID:         "1",
			wantErr:          false,
			wantProjectCount: 0,
			wantSessionCount: 0,
		},
		{
			name: "delete non-existing project returns no error",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj', '/proj', 1000)`)
			},
			deleteID:         "99",
			wantErr:          false,
			wantProjectCount: 1,
			wantSessionCount: 0,
		},
		{
			name: "delete project does not affect other projects",
			setup: func(db *sql.DB) {
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('1', 'Proj1', '/p1', 1000)`)
				db.Exec(`INSERT INTO project (id, name, worktree, time_updated) VALUES ('2', 'Proj2', '/p2', 2000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('10', '1', 'S1', 100, 1000)`)
				db.Exec(`INSERT INTO session (id, project_id, title, time_created, time_updated) VALUES ('20', '2', 'S2', 200, 2000)`)
			},
			deleteID:         "1",
			wantErr:          false,
			wantProjectCount: 1,
			wantSessionCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			tt.setup(db)

			store := &SQLiteStore{db: db}
			err := store.DeleteProject(tt.deleteID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("DeleteProject(%s) error = %v, wantErr %v", tt.deleteID, err, tt.wantErr)
			}

			var projectCount int
			if err := db.QueryRow("SELECT COUNT(*) FROM project").Scan(&projectCount); err != nil {
				t.Fatalf("counting projects: %v", err)
			}
			if projectCount != tt.wantProjectCount {
				t.Errorf("project total count = %d, want %d", projectCount, tt.wantProjectCount)
			}

			var sessionCount int
			if err := db.QueryRow("SELECT COUNT(*) FROM session").Scan(&sessionCount); err != nil {
				t.Fatalf("counting sessions: %v", err)
			}
			if sessionCount != tt.wantSessionCount {
				t.Errorf("session total count = %d, want %d", sessionCount, tt.wantSessionCount)
			}
		})
	}
}

func TestSQLiteStore_Close(t *testing.T) {
	db := setupTestDB(t)
	store := &SQLiteStore{db: db}

	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Verify db is closed by trying to query
	var one int
	if err := db.QueryRow("SELECT 1").Scan(&one); err == nil {
		t.Fatal("expected error after Close, got nil")
	}
}
