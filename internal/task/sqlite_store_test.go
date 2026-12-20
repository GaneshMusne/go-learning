package task

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	// Blank import registers the "sqlite" driver with database/sql via init().
	_ "modernc.org/sqlite"
)

func newTestSQLiteStore(t *testing.T) *SQLiteStore {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	// Keep a single connection for :memory: SQLite so pooled connections don't
	// open separate empty in-memory databases.
	db.SetMaxOpenConns(1)
	// t.Cleanup runs automatically after the test finishes (like JUnit @AfterEach).
	t.Cleanup(func() { _ = db.Close() })

	store, err := NewSQLiteStore(db)
	if err != nil {
		t.Fatalf("NewSQLiteStore failed: %v", err)
	}
	return store
}

func TestSQLiteStoreCRUD(t *testing.T) {
	store := newTestSQLiteStore(t)

	// Insert
	saved, err := store.Save(Task{Title: "Learn database/sql"})
	if err != nil {
		t.Fatalf("Save insert failed: %v", err)
	}
	if saved.ID != 1 || saved.Done {
		t.Fatalf("saved = %+v, want ID=1 Done=false", saved)
	}

	// FindByID
	found, err := store.FindByID(saved.ID)
	if err != nil {
		t.Fatalf("FindByID(%d) failed: %v", saved.ID, err)
	}
	if found != saved {
		t.Errorf("found = %+v, want %+v", found, saved)
	}

	// Update
	found.Done = true
	updated, err := store.Save(found)
	if err != nil {
		t.Fatalf("Save update failed: %v", err)
	}
	if !updated.Done {
		t.Errorf("updated.Done = false, want true")
	}

	// Update missing ID
	if _, err := store.Save(Task{ID: 999, Title: "Ghost"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("update missing error = %v, want %v", err, ErrNotFound)
	}

	// ListAll
	list, err := store.ListAll()
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}
	if len(list) != 1 || !list[0].Done {
		t.Errorf("ListAll = %+v, want 1 Done task", list)
	}

	// Delete & verify ErrNotFound on second delete
	if err := store.Delete(saved.ID); err != nil {
		t.Fatalf("Delete(%d) failed: %v", saved.ID, err)
	}
	if err := store.Delete(saved.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Delete error = %v, want %v", err, ErrNotFound)
	}
}

func TestSQLiteStoreCompleteAll(t *testing.T) {
	store := newTestSQLiteStore(t)

	t1, _ := store.Save(Task{Title: "Already done", Done: true})
	_, _ = store.Save(Task{Title: "Pending 1"})
	_, _ = store.Save(Task{Title: "Pending 2"})

	updated, err := store.CompleteAll(context.Background())
	if err != nil {
		t.Fatalf("CompleteAll failed: %v", err)
	}
	if updated != 2 {
		t.Errorf("CompleteAll updated = %d, want 2 (task %d was already done)", updated, t1.ID)
	}

	tasks, err := store.ListAll()
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}
	for _, task := range tasks {
		if !task.Done {
			t.Errorf("task %+v still not Done after CompleteAll", task)
		}
	}
}

func TestServiceWithSQLiteStore(t *testing.T) {
	// Proves Day 2's Store interface lets Service switch from MemoryStore to SQLite
	// with zero changes to Service!
	svc := NewService(newTestSQLiteStore(t))

	added, err := svc.Add("  Persist to SQLite  ")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if err := svc.Complete(added.ID); err != nil {
		t.Fatalf("Complete failed: %v", err)
	}

	stats, err := svc.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats != (Stats{Total: 1, Done: 1, Pending: 0}) {
		t.Errorf("stats = %+v, want Total=1 Done=1 Pending=0", stats)
	}
}
