package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dokshor/initiative/internal/core/domain"
)

// --- Stubs ---
type stubUserRepo struct {
	user domain.User
	err  error
}

func (r *stubUserRepo) FindByID(_ context.Context, _ int) (domain.User, error) {
	return r.user, r.err
}

type stubTodoRepo struct {
	todos []domain.Todo
	err   error
}

func (r *stubTodoRepo) FindByUserID(_ context.Context, _ int) ([]domain.Todo, error) {
	return r.todos, r.err
}

// --- Service tests ---

func TestGetDashboard(t *testing.T) {
	tests := []struct {
		name           string
		userRepo       *stubUserRepo
		todoRepo       *stubTodoRepo
		wantErr        bool
		wantFullName   string
		wantStatus     string
		wantPending    int
		wantUrgentTask string
		wantHasUrgent  bool
		wantWarning    string
	}{
		{
			name: "happy path with pending todos",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 1, FirstName: "Fabian", LastName: "Ramirez", Age: 30},
			},
			todoRepo: &stubTodoRepo{
				todos: []domain.Todo{
					{ID: 1, Title: "Do something important", Completed: false, UserID: 1},
					{ID: 2, Title: "Already done", Completed: true, UserID: 1},
					{ID: 3, Title: "Another pending", Completed: false, UserID: 1},
				},
			},
			wantFullName:   "Fabian Ramirez",
			wantStatus:     "Rookie",
			wantPending:    2,
			wantUrgentTask: "Do something important",
			wantHasUrgent:  true,
		},
		{
			name: "veteran status for age over 50",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 5, FirstName: "Fabian", LastName: "Ramirez", Age: 65},
			},
			todoRepo:     &stubTodoRepo{todos: []domain.Todo{}},
			wantFullName: "Fabian Ramirez",
			wantStatus:   "Veteran",
		},
		{
			name: "age boundary at exactly 50 is rookie",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 3, FirstName: "Fabian", LastName: "Ramirez", Age: 50},
			},
			todoRepo:     &stubTodoRepo{todos: []domain.Todo{}},
			wantFullName: "Fabian Ramirez",
			wantStatus:   "Rookie",
		},
		{
			name: "age boundary at 51 is veteran",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 3, FirstName: "Fabian", LastName: "Ramirez", Age: 51},
			},
			todoRepo:     &stubTodoRepo{todos: []domain.Todo{}},
			wantFullName: "Fabian Ramirez",
			wantStatus:   "Veteran",
		},
		{
			name: "todos unavailable returns partial result with warning",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 2, FirstName: "Alice", LastName: "Smith", Age: 40},
			},
			todoRepo:     &stubTodoRepo{err: errors.New("connection timeout")},
			wantFullName: "Alice Smith",
			wantStatus:   "Rookie",
			wantWarning:  "Todos Unavailable",
		},
		{
			name:     "user fetch failure returns error",
			userRepo: &stubUserRepo{err: errors.New("user not found")},
			todoRepo: &stubTodoRepo{todos: []domain.Todo{}},
			wantErr:  true,
		},
		{
			name:     "both fetches fail returns user error",
			userRepo: &stubUserRepo{err: errors.New("network failure")},
			todoRepo: &stubTodoRepo{err: errors.New("network failure")},
			wantErr:  true,
		},
		{
			name: "all todos completed means zero pending",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 4, FirstName: "Bob", LastName: "Jones", Age: 25},
			},
			todoRepo: &stubTodoRepo{
				todos: []domain.Todo{
					{ID: 1, Title: "All done", Completed: true, UserID: 4},
					{ID: 2, Title: "Also done", Completed: true, UserID: 4},
				},
			},
			wantFullName: "Bob Jones",
			wantStatus:   "Rookie",
		},
		{
			name: "empty todos list",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 6, FirstName: "Eve", LastName: "Davis", Age: 35},
			},
			todoRepo:     &stubTodoRepo{todos: []domain.Todo{}},
			wantFullName: "Eve Davis",
			wantStatus:   "Rookie",
		},
		{
			name: "single pending todo sets urgent task",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 7, FirstName: "Frank", LastName: "Lee", Age: 28},
			},
			todoRepo: &stubTodoRepo{
				todos: []domain.Todo{
					{ID: 1, Title: "Urgent fix", Completed: false, UserID: 7},
				},
			},
			wantFullName:   "Frank Lee",
			wantStatus:     "Rookie",
			wantPending:    1,
			wantUrgentTask: "Urgent fix",
			wantHasUrgent:  true,
		},
		{
			name: "veteran with todos unavailable",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 8, FirstName: "Grace", LastName: "Kim", Age: 72},
			},
			todoRepo:     &stubTodoRepo{err: errors.New("timeout")},
			wantFullName: "Grace Kim",
			wantStatus:   "Veteran",
			wantWarning:  "Todos Unavailable",
		},
		{
			name: "many pending todos returns first as urgent",
			userRepo: &stubUserRepo{
				user: domain.User{ID: 1, FirstName: "Test", LastName: "User", Age: 33},
			},
			todoRepo: &stubTodoRepo{
				todos: []domain.Todo{
					{ID: 1, Title: "First", Completed: false},
					{ID: 2, Title: "Second", Completed: false},
					{ID: 3, Title: "Third", Completed: false},
					{ID: 4, Title: "Fourth", Completed: false},
					{ID: 5, Title: "Fifth", Completed: false},
				},
			},
			wantFullName:   "Test User",
			wantStatus:     "Rookie",
			wantPending:    5,
			wantUrgentTask: "First",
			wantHasUrgent:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewDashboardService(tc.userRepo, tc.todoRepo)
			got, err := svc.GetDashboard(context.Background(), 1)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.FullName != tc.wantFullName {
				t.Errorf("FullName = %q, want %q", got.FullName, tc.wantFullName)
			}
			if got.Status != tc.wantStatus {
				t.Errorf("Status = %q, want %q", got.Status, tc.wantStatus)
			}
			if got.PendingTaskCount != tc.wantPending {
				t.Errorf("PendingTaskCount = %d, want %d", got.PendingTaskCount, tc.wantPending)
			}
			if got.NextUrgentTask != tc.wantUrgentTask {
				t.Errorf("NextUrgentTask = %q, want %q", got.NextUrgentTask, tc.wantUrgentTask)
			}
			if got.HasUrgentTask != tc.wantHasUrgent {
				t.Errorf("HasUrgentTask = %v, want %v", got.HasUrgentTask, tc.wantHasUrgent)
			}
			if got.Warning != tc.wantWarning {
				t.Errorf("Warning = %q, want %q", got.Warning, tc.wantWarning)
			}
		})
	}
}

func TestGetDashboard_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := NewDashboardService(
		&stubUserRepo{err: context.Canceled},
		&stubTodoRepo{err: context.Canceled},
	)

	_, err := svc.GetDashboard(ctx, 1)
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}
