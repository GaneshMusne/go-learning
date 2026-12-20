package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-learning/internal/task"
)

func newTestRouter() http.Handler {
	svc := task.NewService(task.NewMemoryStore())
	return NewHandler(svc, nil).Routes()
}

func doRequest(t *testing.T, router http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, bodyReader)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndListTasks(t *testing.T) {
	router := newTestRouter()

	createRec := doRequest(t, router, http.MethodPost, "/tasks", `{"title":"Write httptest"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /tasks status = %d, want %d (body: %s)", createRec.Code, http.StatusCreated, createRec.Body.String())
	}

	var created task.Task
	if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID != 1 || created.Title != "Write httptest" || created.Done {
		t.Errorf("created = %+v, want ID=1 Title=%q Done=false", created, "Write httptest")
	}

	listRec := doRequest(t, router, http.MethodGet, "/tasks", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /tasks status = %d, want %d", listRec.Code, http.StatusOK)
	}

	var listed []task.Task
	if err := json.NewDecoder(listRec.Body).Decode(&listed); err != nil {
		t.Fatalf("decode listed tasks: %v", err)
	}
	if len(listed) != 1 || listed[0] != created {
		t.Errorf("listed = %+v, want [%+v]", listed, created)
	}
}

func TestCreateTaskBadRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{bad`},
		{name: "empty title", body: `{"title":"   "}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter()
			rec := doRequest(t, router, http.MethodPost, "/tasks", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func TestCompleteTask(t *testing.T) {
	router := newTestRouter()
	createRec := doRequest(t, router, http.MethodPost, "/tasks", `{"title":"Complete me"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("setup POST /tasks status = %d", createRec.Code)
	}

	completeRec := doRequest(t, router, http.MethodPost, "/tasks/1/complete", "")
	if completeRec.Code != http.StatusOK {
		t.Fatalf("POST /tasks/1/complete status = %d, want %d", completeRec.Code, http.StatusOK)
	}

	listRec := doRequest(t, router, http.MethodGet, "/tasks", "")
	var tasks []task.Task
	if err := json.NewDecoder(listRec.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(tasks) != 1 || !tasks[0].Done {
		t.Errorf("tasks = %+v, want task 1 Done=true", tasks)
	}

	t.Run("missing task returns 404", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPost, "/tasks/999/complete", "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("invalid id returns 400", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPost, "/tasks/abc/complete", "")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestDeleteTask(t *testing.T) {
	router := newTestRouter()
	createRec := doRequest(t, router, http.MethodPost, "/tasks", `{"title":"Delete me"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("setup POST /tasks status = %d", createRec.Code)
	}

	delRec := doRequest(t, router, http.MethodDelete, "/tasks/1", "")
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /tasks/1 status = %d, want %d", delRec.Code, http.StatusNoContent)
	}
	if delRec.Body.Len() != 0 {
		t.Errorf("DELETE 204 body = %q, want empty", delRec.Body.String())
	}

	listRec := doRequest(t, router, http.MethodGet, "/tasks", "")
	var tasks []task.Task
	if err := json.NewDecoder(listRec.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("tasks = %+v, want empty", tasks)
	}

	tests := []struct {
		name   string
		target string
		want   int
	}{
		{name: "missing task returns 404", target: "/tasks/1", want: http.StatusNotFound},
		{name: "non-numeric id returns 400", target: "/tasks/abc", want: http.StatusBadRequest},
		{name: "non-positive id returns 400", target: "/tasks/-5", want: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, router, http.MethodDelete, tc.target, "")
			if rec.Code != tc.want {
				t.Errorf("DELETE %s status = %d, want %d", tc.target, rec.Code, tc.want)
			}
		})
	}
}

func TestRecoverMiddleware(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	panicking := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	rec := doRequest(t, RecoverMiddleware(logger)(panicking), http.MethodGet, "/boom", "")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestTaskStats(t *testing.T) {
	router := newTestRouter()
	if rec := doRequest(t, router, http.MethodPost, "/tasks", `{"title":"First"}`); rec.Code != http.StatusCreated {
		t.Fatalf("setup POST 1 status = %d", rec.Code)
	}
	if rec := doRequest(t, router, http.MethodPost, "/tasks", `{"title":"Second"}`); rec.Code != http.StatusCreated {
		t.Fatalf("setup POST 2 status = %d", rec.Code)
	}
	if rec := doRequest(t, router, http.MethodPost, "/tasks/1/complete", ""); rec.Code != http.StatusOK {
		t.Fatalf("setup complete status = %d", rec.Code)
	}

	rec := doRequest(t, router, http.MethodGet, "/tasks/stats", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /tasks/stats status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got task.Stats
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	want := task.Stats{Total: 2, Done: 1, Pending: 1}
	if got != want {
		t.Errorf("GET /tasks/stats = %+v, want %+v", got, want)
	}
}

func TestHealthz(t *testing.T) {
	t.Run("returns 200 when healthy", func(t *testing.T) {
		router := NewHandler(task.NewService(task.NewMemoryStore()), func(context.Context) error {
			return nil
		}).Routes()

		rec := doRequest(t, router, http.MethodGet, "/healthz", "")
		if rec.Code != http.StatusOK {
			t.Errorf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("returns 503 when dependency check fails", func(t *testing.T) {
		router := NewHandler(task.NewService(task.NewMemoryStore()), func(context.Context) error {
			return errors.New("db down")
		}).Routes()

		rec := doRequest(t, router, http.MethodGet, "/healthz", "")
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("GET /healthz status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}
