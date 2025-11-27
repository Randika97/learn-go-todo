package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteStore implements TodoStore using SQLite for persistence.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens or creates the sqlite database at path and applies migrations
// from the migrations/ directory next to the binary (or CWD) if present.
func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	// enable WAL for better concurrency
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, err
	}

	s := &SQLiteStore{db: db}
	if err := s.applyMigrations(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLiteStore) applyMigrations() error {
	// look for migrations directory relative to current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	migDir := filepath.Join(cwd, "migrations")
	entries, err := os.ReadDir(migDir)
	if err != nil {
		// no migrations dir is not fatal
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	files := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		files = append(files, e.Name())
	}
	sort.Strings(files)
	for _, f := range files {
		if !strings.HasSuffix(f, ".sql") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(migDir, f))
		if err != nil {
			return err
		}
		if _, err := s.db.Exec(string(data)); err != nil {
			return fmt.Errorf("migration %s failed: %w", f, err)
		}
	}
	return nil
}

func (s *SQLiteStore) Create(t Todo) (Todo, error) {
	res, err := s.db.Exec("INSERT INTO todos(title, completed) VALUES(?, ?)", t.Title, t.Completed)
	if err != nil {
		return Todo{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Todo{}, err
	}
	t.ID = int(id)
	return t, nil
}

func (s *SQLiteStore) List(limit, offset int, q string) ([]Todo, error) {
	var rows *sql.Rows
	var err error
	if q != "" {
		qv := "%%%" + strings.ToLower(q) + "%%%"
		if limit > 0 {
			rows, err = s.db.Query("SELECT id, title, completed FROM todos WHERE lower(title) LIKE ? ORDER BY id LIMIT ? OFFSET ?", qv, limit, offset)
		} else {
			rows, err = s.db.Query("SELECT id, title, completed FROM todos WHERE lower(title) LIKE ? ORDER BY id", qv)
		}
	} else {
		if limit > 0 {
			rows, err = s.db.Query("SELECT id, title, completed FROM todos ORDER BY id LIMIT ? OFFSET ?", limit, offset)
		} else {
			rows, err = s.db.Query("SELECT id, title, completed FROM todos ORDER BY id")
		}
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Todo{}
	for rows.Next() {
		var t Todo
		var completedInt int
		if err := rows.Scan(&t.ID, &t.Title, &completedInt); err != nil {
			return nil, err
		}
		t.Completed = completedInt != 0
		out = append(out, t)
	}
	return out, nil
}

func (s *SQLiteStore) Get(id int) (Todo, bool, error) {
	var t Todo
	var completedInt int
	row := s.db.QueryRow("SELECT id, title, completed FROM todos WHERE id = ?", id)
	if err := row.Scan(&t.ID, &t.Title, &completedInt); err != nil {
		if err == sql.ErrNoRows {
			return Todo{}, false, nil
		}
		return Todo{}, false, err
	}
	t.Completed = completedInt != 0
	return t, true, nil
}

func (s *SQLiteStore) Update(id int, t Todo) (Todo, bool, error) {
	res, err := s.db.Exec("UPDATE todos SET title = ?, completed = ? WHERE id = ?", t.Title, t.Completed, id)
	if err != nil {
		return Todo{}, false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Todo{}, false, err
	}
	if n == 0 {
		return Todo{}, false, nil
	}
	t.ID = id
	return t, true, nil
}

func (s *SQLiteStore) Delete(id int) (bool, error) {
	res, err := s.db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
