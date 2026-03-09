package port

import (
	"context"

	"github.com/dokshor/initiative/internal/core/domain"
)

type DashboardServicePort interface {
	GetDashboard(ctx context.Context, userID int) (domain.DashboardResult, error)
}
