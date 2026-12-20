package task

import (
	"context"
	"strings"
)

type Stats struct {
	Total   int `json:"total"`
	Done    int `json:"done"`
	Pending int `json:"pending"`
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) Add(title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrEmptyTitle
	}
	return s.store.Save(Task{Title: trimmed})
}

func (s *Service) Complete(id int) error {
	task, err := s.store.FindByID(id)
	if err != nil {
		return err
	}
	task.Done = true
	_, err = s.store.Save(task)
	return err
}

func (s *Service) List() ([]Task, error) {
	return s.store.ListAll()
}

func (s *Service) Delete(id int) error {
	return s.store.Delete(id)
}

type statsResult struct {
	stats Stats
	err   error
}

// Stats computes task counts concurrently while respecting ctx cancellation/deadlines.
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	// Fail fast if ctx is already cancelled; otherwise select picks randomly when
	// both ch and ctx.Done() are ready at the same instant.
	if err := ctx.Err(); err != nil {
		return Stats{}, err
	}

	// Buffered channel (capacity 1) lets the goroutine finish and exit even if
	// ctx.Done() wins the select race and no receiver reads ch.
	ch := make(chan statsResult, 1)

	go func() {
		tasks, err := s.store.ListAll()
		if err != nil {
			ch <- statsResult{err: err}
			return
		}
		var stats Stats
		stats.Total = len(tasks)
		for _, t := range tasks {
			if t.Done {
				stats.Done++
			} else {
				stats.Pending++
			}
		}
		ch <- statsResult{stats: stats}
	}()

	// Wait for whichever completes first: the calculation or ctx timeout/cancel.
	select {
	case res := <-ch:
		return res.stats, res.err
	case <-ctx.Done():
		return Stats{}, ctx.Err()
	}
}
