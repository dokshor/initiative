// Package service implements the application's use cases by orchestrating
// domain logic and outbound port calls.
package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/dokshor/initiative/internal/core/domain"
	"github.com/dokshor/initiative/internal/core/port"
)

type DashboardService struct {
	users port.UserRepository
	todos port.TodoRepository
}

func NewDashboardService(users port.UserRepository, todos port.TodoRepository) *DashboardService {
	return &DashboardService{
		users: users,
		todos: todos,
	}
}

func (s *DashboardService) GetDashboard(ctx context.Context, userID int) (domain.DashboardResult, error) {
	type userResult struct {
		user domain.User
		err  error
	}
	type todoResult struct {
		todos []domain.Todo
		err   error
	}

	var (
		ur userResult
		tr todoResult
		wg sync.WaitGroup
	)

	wg.Add(2)

	go func() {
		defer wg.Done()
		ur.user, ur.err = s.users.FindByID(ctx, userID)
	}()

	go func() {
		defer wg.Done()
		tr.todos, tr.err = s.todos.FindByUserID(ctx, userID)
	}()

	wg.Wait()

	if ur.err != nil {
		return domain.DashboardResult{}, fmt.Errorf("user lookup failed: %w", ur.err)
	}

	result := domain.DashboardResult{
		ID:       ur.user.ID,
		FullName: ur.user.FullName(),
		Status:   ur.user.Status(),
	}

	// Partial failure: return what we have with a warning.
	if tr.err != nil {
		result.Warning = "Todos Unavailable"
		return result, nil
	}

	pending := domain.PendingTodos(tr.todos)
	result.PendingTaskCount = len(pending)

	if len(pending) > 0 {
		result.NextUrgentTask = pending[0].Title
		result.HasUrgentTask = true
	}

	return result, nil
}
