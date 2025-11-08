package inmemory

import (
	"ar-progression/internal/entities"
	"context"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"sync"
)

// RepoMemory — in-memory реализация InterfaceProgressionRepository
type RepoMemory struct {
	mu     sync.RWMutex
	nextID int64
	tasks  map[int64]*entities.ProgressionTask
}

func New() *RepoMemory {
	return &RepoMemory{
		tasks: make(map[int64]*entities.ProgressionTask),
	}
}

func Module() fx.Option {
	return fx.Module("repository memory",
		fx.Provide(
			New,
		),

		fx.Invoke(
			func(lc fx.Lifecycle, pg *RepoMemory) {
				lc.Append(fx.Hook{
					OnStart: pg.OnStart,
					OnStop:  pg.OnStop,
				})
			},
		),
		fx.Decorate(func(log *zap.Logger) *zap.Logger {
			return log.Named("repository")
		}),
	)
}

func (r *RepoMemory) OnStart(_ context.Context) error {
	return nil
}

func (r *RepoMemory) OnStop(_ context.Context) error {
	return nil
}
