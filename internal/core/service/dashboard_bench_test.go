package service

import (
	"context"
	"testing"

	"github.com/dokshor/initiative/internal/core/domain"
)

func BenchmarkGetDashboard_HappyPath(b *testing.B) {
	svc := NewDashboardService(
		&stubUserRepo{
			user: domain.User{ID: 1, FirstName: "Fabian", LastName: "Ramirez", Age: 30},
		},
		&stubTodoRepo{
			todos: []domain.Todo{
				{ID: 1, Title: "Task A", Completed: false},
				{ID: 2, Title: "Task B", Completed: true},
				{ID: 3, Title: "Task C", Completed: false},
			},
		},
	)

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		svc.GetDashboard(ctx, 1)
	}
}

func BenchmarkGetDashboard_PartialFailure(b *testing.B) {
	svc := NewDashboardService(
		&stubUserRepo{
			user: domain.User{ID: 1, FirstName: "Fabian", LastName: "Ramirez", Age: 30},
		},
		&stubTodoRepo{err: context.DeadlineExceeded},
	)

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		svc.GetDashboard(ctx, 1)
	}
}

func BenchmarkGetDashboard_LargeTodoList(b *testing.B) {
	todos := make([]domain.Todo, 1000)
	for i := range todos {
		todos[i] = domain.Todo{ID: i, Title: "Task", Completed: i%2 == 0}
	}

	svc := NewDashboardService(
		&stubUserRepo{
			user: domain.User{ID: 1, FirstName: "Fabian", LastName: "Ramirez", Age: 30},
		},
		&stubTodoRepo{todos: todos},
	)

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		svc.GetDashboard(ctx, 1)
	}
}

// --- Benchmark: domain operations ---

func BenchmarkPendingTodos(b *testing.B) {
	todos := make([]domain.Todo, 500)
	for i := range todos {
		todos[i] = domain.Todo{ID: i, Title: "Task", Completed: i%3 == 0}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		domain.PendingTodos(todos)
	}
}

func BenchmarkUserFullName(b *testing.B) {
	u := domain.User{FirstName: "Fabian", LastName: "Ramirez"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		u.FullName()
	}
}

func BenchmarkUserStatus(b *testing.B) {
	u := domain.User{Age: 42}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		u.Status()
	}
}
