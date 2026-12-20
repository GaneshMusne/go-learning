package task

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SQLiteStore implements Store backed by a SQL database via database/sql.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore ensures the tasks table exists and returns a ready SQLiteStore.
func NewSQLiteStore(db *sql.DB) (*SQLiteStore, error) {
	const schema = `
	CREATE TABLE IF NOT EXISTS tasks (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		done  BOOLEAN NOT NULL DEFAULT 0
	);`
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("create tasks schema: %w", err)
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Save(t Task) (Task, error) {
	if t.ID == 0 {
		res, err := s.db.Exec("INSERT INTO tasks (title, done) VALUES (?, ?)", t.Title, t.Done)
		if err != nil {
			return Task{}, fmt.Errorf("insert task: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return Task{}, fmt.Errorf("read inserted id: %w", err)
		}
		t.ID = int(id)
		return t, nil
	}

	res, err := s.db.Exec("UPDATE tasks SET title = ?, done = ? WHERE id = ?", t.Title, t.Done, t.ID)
	if err != nil {
		return Task{}, fmt.Errorf("update task %d: %w", t.ID, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return Task{}, fmt.Errorf("check updated rows: %w", err)
	}
	if rows == 0 {
		return Task{}, fmt.Errorf("update task %d: %w", t.ID, ErrNotFound)
	}
	return t, nil
}

func (s *SQLiteStore) FindByID(id int) (Task, error) {
	var t Task
	err := s.db.QueryRow("SELECT id, title, done FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Done)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, fmt.Errorf("find task %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Task{}, fmt.Errorf("find task %d: %w", id, err)
	}
	return t, nil
}

func (s *SQLiteStore) ListAll() ([]Task, error) {
	rows, err := s.db.Query("SELECT id, title, done FROM tasks ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	// Always close rows so the underlying connection returns to the sql.DB pool.
	defer rows.Close()

	// Initialize non-nil slice so empty results serialize to [] instead of null.
	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	// Check rows.Err() after the loop to catch mid-iteration errors.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}
	return tasks, nil
}

func (s *SQLiteStore) Delete(id int) error {
	res, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("delete task %d: %w", id, ErrNotFound)
	}
	return nil
}

// CompleteAll marks all pending tasks done inside an explicit SQL transaction.
// Unlike Spring's @Transactional proxy, Go transactions are explicit and easy to trace.
func (s *SQLiteStore) CompleteAll(ctx context.Context) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	// Safe no-op once tx.Commit() succeeds; automatically rolls back on any early return.
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "UPDATE tasks SET done = 1 WHERE done = 0")
	if err != nil {
		return 0, fmt.Errorf("complete all tasks: %w", err)
	}
	updated, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("check completed rows: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return updated, nil
}
