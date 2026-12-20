package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrNotFound   = errors.New("task not found")
	ErrEmptyTitle = errors.New("task title cannot be empty")
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

// String implements fmt.Stringer (similar to Java's toString()).
func (t Task) String() string {
	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	return fmt.Sprintf("#%d %s %s", t.ID, status, t.Title)
}

type Tracker struct {
	nextID int
	tasks  map[int]Task
}

func NewTracker() *Tracker {
	tracker := Tracker{
		nextID: 1,
		tasks:  make(map[int]Task),
	}
	return &tracker
}

// Add validates the title, assigns the next ID, stores the task, and returns it.
func (t *Tracker) Add(title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}

	task := Task{
		ID:    t.nextID,
		Title: trimmed,
	}
	t.nextID++
	t.tasks[task.ID] = task
	return task, nil
}

// Complete the task with task id
func (t *Tracker) Complete(id int) error {
	task, ok := t.tasks[id]
	if !ok {
		return fmt.Errorf("complete task %d: %w", id, ErrNotFound)
	}
	task.Done = true
	t.tasks[id] = task
	return nil
}

// List the all tasks form tracker
func (t *Tracker) List() []Task {
	result := make([]Task, 0, len(t.tasks))

	for _, task := range t.tasks {
		result = append(result, task)
	}
	slices.SortFunc(result, func(a, b Task) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}

// Delete task by id
func (t *Tracker) Delete(id int) error {
	_, ok := t.tasks[id]
	if !ok {
		return fmt.Errorf("delete task %d: %w", id, ErrNotFound)
	}
	delete(t.tasks, id)
	return nil
}

// List the pending tasks
func (t *Tracker) Pending() []Task {
	result := make([]Task, 0, len(t.tasks))
	for _, task := range t.tasks {
		if !task.Done {
			result = append(result, task)
		}
	}
	slices.SortFunc(result, func(a, b Task) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}

func main() {
	//Initialize the tracker
	tracker := NewTracker()

	t1, err := tracker.Add("Learn Go basics")
	if err != nil {
		fmt.Println("unexpected error: ", err)
	}
	fmt.Println("Added: ", t1)

	if err := tracker.Complete(2); err != nil {
		fmt.Println("expected error: ", err)
	}
	tracker.Add("Learn Python basics")
	tracker.Add("Learn Java basics")
	tracker.Add("Learn Nothing")
	tracker.Delete(4)
	if err := tracker.Delete(5); err != nil {
		fmt.Println("expected error: ", err)
	}
	tracker.Complete(1)
	tracker.Complete(2)

	currTasks := tracker.List()

	fmt.Println("--- Current Task List ---")
	for i := range currTasks {
		fmt.Println(currTasks[i])
	}

	var pendingTasks []Task
	pendingTasks = tracker.Pending()

	fmt.Println("--- Pending Task List ---")
	for i := range pendingTasks {
		fmt.Println(pendingTasks[i])
	}
}
