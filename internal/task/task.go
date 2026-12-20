package task

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
)

var (
	ErrNotFound   = errors.New("task not found")
	ErrEmptyTitle = errors.New("task title cannot be empty")
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// String implements fmt.Stringer (similar to Java's toString()).
func (t Task) String() string {
	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	return fmt.Sprintf("#%d %s %s", t.ID, status, t.Title)
}

type Store interface {
	Save(t Task) (Task, error)
	FindByID(id int) (Task, error)
	ListAll() ([]Task, error)
	Delete(id int) error
}

type MemoryStore struct {
	mu     sync.RWMutex
	nextID int
	tasks  map[int]Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 1,
		tasks:  make(map[int]Task),
	}
}

func (m *MemoryStore) Save(t Task) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t.ID == 0 {
		t.ID = m.nextID
		m.nextID++
	}
	m.tasks[t.ID] = t
	return t, nil
}

func (m *MemoryStore) FindByID(id int) (Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	task, ok := m.tasks[id]
	if !ok {
		return Task{}, fmt.Errorf("find task %d: %w", id, ErrNotFound)
	}
	return task, nil
}

func (m *MemoryStore) ListAll() ([]Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Task, 0, len(m.tasks))
	for _, task := range m.tasks {
		result = append(result, task)
	}
	slices.SortFunc(result, func(a, b Task) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return result, nil
}

func (m *MemoryStore) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.tasks[id]
	if !ok {
		return fmt.Errorf("delete task %d: %w", id, ErrNotFound)
	}
	delete(m.tasks, id)
	return nil
}
