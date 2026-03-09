package dummyjson

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dokshor/initiative/internal/core/domain"
)

// todoDTO is the JSON shape of a single todo from dummyjson.
type todoDTO struct {
	ID        int    `json:"id"`
	Todo      string `json:"todo"`
	Completed bool   `json:"completed"`
	UserID    int    `json:"userId"`
}

// todosResponseDTO wraps the paginated response from dummyjson.
type todosResponseDTO struct {
	Todos []todoDTO `json:"todos"`
}

// TodoRepository fetches todo items from the dummyjson API.
type TodoRepository struct {
	baseURL string
	client  *http.Client
}

// NewTodoRepository creates a repository with the given configuration.
func NewTodoRepository(cfg Config) *TodoRepository {
	return &TodoRepository{
		baseURL: cfg.BaseURL,
		client:  cfg.HTTPClient,
	}
}

// FindByUserID retrieves all todos belonging to a user.
func (r *TodoRepository) FindByUserID(ctx context.Context, userID int) ([]domain.Todo, error) {
	url := fmt.Sprintf("%s/todos/user/%d", r.baseURL, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting todos for user %d: %w", userID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d for todos of user %d", resp.StatusCode, userID)
	}

	var dto todosResponseDTO
	if err := json.NewDecoder(resp.Body).Decode(&dto); err != nil {
		return nil, fmt.Errorf("decoding todos response: %w", err)
	}

	todos := make([]domain.Todo, len(dto.Todos))
	for i, t := range dto.Todos {
		todos[i] = domain.Todo{
			ID:        t.ID,
			Title:     t.Todo,
			Completed: t.Completed,
			UserID:    t.UserID,
		}
	}

	return todos, nil
}
