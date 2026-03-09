package dummyjson

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dokshor/initiative/internal/core/domain"
)

// userDTO is the JSON shape returned by the dummyjson users endpoint.
// Kept private to this package — external code only sees domain.User.
type userDTO struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       int    `json:"age"`
}

// UserRepository fetches user profiles from the dummyjson API.
type UserRepository struct {
	baseURL string
	client  *http.Client
}

// NewUserRepository creates a repository with the given configuration.
func NewUserRepository(cfg Config) *UserRepository {
	return &UserRepository{
		baseURL: cfg.BaseURL,
		client:  cfg.HTTPClient,
	}
}

// FindByID retrieves a single user by their ID.
func (r *UserRepository) FindByID(ctx context.Context, id int) (domain.User, error) {
	url := fmt.Sprintf("%s/users/%d", r.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.User{}, fmt.Errorf("building request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return domain.User{}, fmt.Errorf("requesting user %d: %w", id, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.User{}, fmt.Errorf("unexpected status %d for user %d", resp.StatusCode, id)
	}

	var dto userDTO
	if err := json.NewDecoder(resp.Body).Decode(&dto); err != nil {
		return domain.User{}, fmt.Errorf("decoding user response: %w", err)
	}

	return domain.User{
		ID:        dto.ID,
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Age:       dto.Age,
	}, nil
}
