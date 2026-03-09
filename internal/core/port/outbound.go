package port

import (
	"context"

	"github.com/dokshor/initiative/internal/core/domain"
)

type UserRepository interface {
	FindByID(ctx context.Context, id int) (domain.User, error)
}

type TodoRepository interface {
	FindByUserID(ctx context.Context, userID int) ([]domain.Todo, error)
}
