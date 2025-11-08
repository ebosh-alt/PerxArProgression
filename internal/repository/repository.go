package repository

import (
	"ar-progression/internal/entities"
	"ar-progression/internal/repository/inmemory"
	"context"
	"fmt"
	"go.uber.org/fx"
	"time"
)

// InterfaceProgressionRepository определяет контракт хранилища задач прогрессии
type InterfaceProgressionRepository interface {
	CreateTask(task *entities.ProgressionTask) (int64, error)
	UpdateTask(task *entities.ProgressionTask) error
	GetTasks() ([]*entities.ProgressionTask, error)
	DeleteExpired(before time.Time) error
}

type InterfaceRepository interface {
	InterfaceProgressionRepository
	OnStart(_ context.Context) error
	OnStop(_ context.Context) error
}
type Repository struct {
	repo InterfaceRepository
}

func New(name string) fx.Option {
	switch name {
	case "memory":
		var _ InterfaceRepository = (*inmemory.RepoMemory)(nil)
		return fx.Options(
			inmemory.Module(),
			fx.Provide(func(pg *inmemory.RepoMemory) InterfaceRepository {
				return pg
			}),
		)
	}

	return fx.Error(fmt.Errorf("repository %q is not supported", name))
}
