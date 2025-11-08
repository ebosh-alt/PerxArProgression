package usecase

import (
	"ar-progression/internal/entities"
	"ar-progression/internal/usecase/domain"
	"context"
	"go.uber.org/fx"
)

type InterfaceProgressionUsecase interface {
	// Enqueue — добавить задачу в очередь
	Enqueue(ctx context.Context, n int, d, n1, intervalSec, ttlSec float64) (int64, error)

	// List — получить список всех задач
	List(ctx context.Context) ([]*entities.ProgressionTask, error)
}

type InterfaceUsecase interface {
	OnStart(_ context.Context) error
	OnStop(_ context.Context) error

	InterfaceProgressionUsecase
}

type Usecase struct {
	InterfaceUsecase
}

func New() fx.Option {
	var _ InterfaceUsecase = (*domain.Usecase)(nil)
	return fx.Options(
		domain.Module(),
		fx.Provide(func(uc *domain.Usecase) InterfaceUsecase {
			return uc
		}),
	)
}
