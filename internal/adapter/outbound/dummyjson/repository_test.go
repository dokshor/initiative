package dummyjson

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, Config) {
	t.Helper()
	ts := httptest.NewServer(handler)
	cfg := Config{
		BaseURL:    ts.URL,
		HTTPClient: ts.Client(),
	}
	return ts, cfg
}

func TestUserRepository_FindByID_Success(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":        1,
			"firstName": "Emily",
			"lastName":  "Johnson",
			"age":       28,
			"email":     "emily@example.com", // extra fields should be ignored
		})
	})
	defer ts.Close()

	repo := NewUserRepository(cfg)
	user, err := repo.FindByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("ID = %d, want 1", user.ID)
	}
	if user.FirstName != "Emily" {
		t.Errorf("FirstName = %q, want %q", user.FirstName, "Emily")
	}
	if user.LastName != "Johnson" {
		t.Errorf("LastName = %q, want %q", user.LastName, "Johnson")
	}
	if user.Age != 28 {
		t.Errorf("Age = %d, want 28", user.Age)
	}
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	defer ts.Close()

	repo := NewUserRepository(cfg)
	_, err := repo.FindByID(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestUserRepository_FindByID_ServerError(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	defer ts.Close()

	repo := NewUserRepository(cfg)
	_, err := repo.FindByID(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
}

func TestUserRepository_FindByID_MalformedJSON(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	})
	defer ts.Close()

	repo := NewUserRepository(cfg)
	_, err := repo.FindByID(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestUserRepository_FindByID_ContextCancelled(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repo := NewUserRepository(cfg)
	_, err := repo.FindByID(ctx, 1)
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}

func TestTodoRepository_FindByUserID_Success(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/todos/user/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"todos": []map[string]any{
				{"id": 1, "todo": "Learn Go", "completed": false, "userId": 1},
				{"id": 2, "todo": "Write tests", "completed": true, "userId": 1},
			},
			"total": 2,
			"skip":  0,
			"limit": 30,
		})
	})
	defer ts.Close()

	repo := NewTodoRepository(cfg)
	todos, err := repo.FindByUserID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(todos) != 2 {
		t.Fatalf("got %d todos, want 2", len(todos))
	}

	// Verify the DTO → domain mapping (field "todo" → Title)
	if todos[0].Title != "Learn Go" {
		t.Errorf("todos[0].Title = %q, want %q", todos[0].Title, "Learn Go")
	}
	if todos[0].Completed != false {
		t.Error("todos[0] should not be completed")
	}
	if todos[1].Title != "Write tests" {
		t.Errorf("todos[1].Title = %q, want %q", todos[1].Title, "Write tests")
	}
	if todos[1].Completed != true {
		t.Error("todos[1] should be completed")
	}
}

func TestTodoRepository_FindByUserID_EmptyList(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"todos": []map[string]any{},
			"total": 0,
		})
	})
	defer ts.Close()

	repo := NewTodoRepository(cfg)
	todos, err := repo.FindByUserID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("got %d todos, want 0", len(todos))
	}
}

func TestTodoRepository_FindByUserID_ServerError(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	defer ts.Close()

	repo := NewTodoRepository(cfg)
	_, err := repo.FindByUserID(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
}

func TestTodoRepository_FindByUserID_MalformedJSON(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json at all`))
	})
	defer ts.Close()

	repo := NewTodoRepository(cfg)
	_, err := repo.FindByUserID(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

func TestTodoRepository_FindByUserID_ContextCancelled(t *testing.T) {
	ts, cfg := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	repo := NewTodoRepository(cfg)
	_, err := repo.FindByUserID(ctx, 1)
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}
