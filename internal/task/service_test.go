package task

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestServiceAdd(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		wantTitle string
		wantErr   error
	}{
		{name: "valid title", title: "Write tests", wantTitle: "Write tests", wantErr: nil},
		{name: "trims spaces", title: "  Go  ", wantTitle: "Go", wantErr: nil},
		{name: "blank title", title: "   ", wantErr: ErrEmptyTitle},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(NewMemoryStore())
			got, err := svc.Add(tc.title)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Add(%q) error = %v, want %v", tc.title, err, tc.wantErr)
			}
			if tc.wantErr == nil && got.Title != tc.wantTitle {
				t.Errorf("Add(%q) title = %q, want %q", tc.title, got.Title, tc.wantTitle)
			}
		})
	}
}

func TestServiceComplete(t *testing.T) {
	t.Run("marks existing task done", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		added, err := svc.Add("Learn interfaces")
		if err != nil {
			t.Fatalf("setup Add failed: %v", err)
		}

		if err := svc.Complete(added.ID); err != nil {
			t.Fatalf("Complete(%d) unexpected error: %v", added.ID, err)
		}

		tasks, err := svc.List()
		if err != nil {
			t.Fatalf("List() unexpected error: %v", err)
		}
		if len(tasks) != 1 || !tasks[0].Done {
			t.Errorf("got tasks %+v, want task %d Done=true", tasks, added.ID)
		}
	})

	t.Run("missing task returns ErrNotFound", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		err := svc.Complete(999)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Complete(999) error = %v, want %v", err, ErrNotFound)
		}
	})
}

func TestServiceList(t *testing.T) {
	t.Run("empty store returns empty slice", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		got, err := svc.List()
		if err != nil {
			t.Fatalf("List() unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("List() len = %d, want 0", len(got))
		}
	})

	t.Run("returns tasks sorted by ID", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		titles := []string{"First", "Second", "Third"}
		for _, title := range titles {
			if _, err := svc.Add(title); err != nil {
				t.Fatalf("setup Add(%q) failed: %v", title, err)
			}
		}

		got, err := svc.List()
		if err != nil {
			t.Fatalf("List() unexpected error: %v", err)
		}
		if len(got) != len(titles) {
			t.Fatalf("List() len = %d, want %d", len(got), len(titles))
		}
		for i, wantTitle := range titles {
			if got[i].ID != i+1 || got[i].Title != wantTitle {
				t.Errorf("got[%d] = %+v, want ID=%d Title=%q", i, got[i], i+1, wantTitle)
			}
		}
	})
}

func TestServiceDelete(t *testing.T) {
	t.Run("deletes existing task", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		t1, err := svc.Add("Keep me")
		if err != nil {
			t.Fatalf("setup Add failed: %v", err)
		}
		t2, err := svc.Add("Delete me")
		if err != nil {
			t.Fatalf("setup Add failed: %v", err)
		}

		if err := svc.Delete(t2.ID); err != nil {
			t.Fatalf("Delete(%d) unexpected error: %v", t2.ID, err)
		}

		got, err := svc.List()
		if err != nil {
			t.Fatalf("List() unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != t1.ID {
			t.Errorf("after Delete(%d), List() = %+v, want only task %d", t2.ID, got, t1.ID)
		}
	})

	t.Run("missing task returns ErrNotFound", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		err := svc.Delete(404)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Delete(404) error = %v, want %v", err, ErrNotFound)
		}
	})
}

// failingStore is a lightweight fake Store (no Mockito needed in Go).
type failingStore struct {
	err error
}

func (f failingStore) Save(t Task) (Task, error)  { return Task{}, f.err }
func (f failingStore) FindByID(int) (Task, error) { return Task{}, f.err }
func (f failingStore) ListAll() ([]Task, error)   { return nil, f.err }
func (f failingStore) Delete(int) error           { return f.err }

func TestServicePropagatesStoreError(t *testing.T) {
	dbErr := errors.New("connection refused")
	svc := NewService(failingStore{err: dbErr})

	if _, err := svc.Add("Will fail"); !errors.Is(err, dbErr) {
		t.Errorf("Add error = %v, want %v", err, dbErr)
	}
	if _, err := svc.List(); !errors.Is(err, dbErr) {
		t.Errorf("List error = %v, want %v", err, dbErr)
	}
	if err := svc.Complete(1); !errors.Is(err, dbErr) {
		t.Errorf("Complete error = %v, want %v", err, dbErr)
	}
	if err := svc.Delete(1); !errors.Is(err, dbErr) {
		t.Errorf("Delete error = %v, want %v", err, dbErr)
	}
}

func TestConcurrentAdds(t *testing.T) {
	svc := NewService(NewMemoryStore())
	const workers = 20

	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := svc.Add(fmt.Sprintf("Task %d", n)); err != nil {
				t.Errorf("Add(%d) error: %v", n, err)
			}
			if _, err := svc.List(); err != nil {
				t.Errorf("List() error: %v", err)
			}
		}(i)
	}
	wg.Wait()

	got, err := svc.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(got) != workers {
		t.Errorf("len(List()) = %d, want %d", len(got), workers)
	}
}

func TestServiceStats(t *testing.T) {
	t.Run("computes task totals", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		t1, err := svc.Add("Done task")
		if err != nil {
			t.Fatalf("setup Add failed: %v", err)
		}
		if _, err := svc.Add("Pending task"); err != nil {
			t.Fatalf("setup Add failed: %v", err)
		}
		if err := svc.Complete(t1.ID); err != nil {
			t.Fatalf("setup Complete failed: %v", err)
		}

		got, err := svc.Stats(context.Background())
		if err != nil {
			t.Fatalf("Stats() unexpected error: %v", err)
		}
		want := Stats{Total: 2, Done: 1, Pending: 1}
		if got != want {
			t.Errorf("Stats() = %+v, want %+v", got, want)
		}
	})

	t.Run("respects cancelled context", func(t *testing.T) {
		svc := NewService(NewMemoryStore())
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := svc.Stats(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Stats(cancelled) error = %v, want %v", err, context.Canceled)
		}
	})
}
