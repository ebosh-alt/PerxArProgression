package domain

import (
	"ar-progression/config"
	"ar-progression/internal/entities"
	"ar-progression/internal/repository"
	"context"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"sync"
)

type Usecase struct {
	log  *zap.Logger
	cfg  *config.Config
	repo repository.InterfaceRepository
	ctx  context.Context

	mu               sync.Mutex
	enqueueCh        chan *entities.ProgressionTask
	progressionQueue chan *entities.ProgressionTask
	dispatcherCancel context.CancelFunc
	dispatcherWG     sync.WaitGroup
}

func New(
	log *zap.Logger,
	cfg *config.Config,
	ctx context.Context,
	repo repository.InterfaceRepository,
) (*Usecase, error) {
	return &Usecase{
		log:              log,
		cfg:              cfg,
		ctx:              ctx,
		repo:             repo,
		enqueueCh:        make(chan *entities.ProgressionTask),
		progressionQueue: make(chan *entities.ProgressionTask),
	}, nil
}

func Module() fx.Option {
	return fx.Module("usecase",
		fx.Provide(
			New,
		),

		fx.Invoke(
			func(lc fx.Lifecycle, uc *Usecase) {
				lc.Append(fx.Hook{
					OnStart: uc.OnStart,
					OnStop:  uc.OnStop,
				})
			},
		),
		fx.Decorate(func(log *zap.Logger) *zap.Logger {
			return log.Named("usecase")
		}),
	)
}

func (u *Usecase) OnStart(_ context.Context) error {
	maxConcurrency := u.cfg.Server.MaxConcurrency
	if maxConcurrency <= 0 {
		maxConcurrency = 1
		u.log.Warn("max concurrency not provided, defaulting to 1")
	}

	dispatcherCtx, cancel := context.WithCancel(u.ctx)
	u.dispatcherCancel = cancel
	u.dispatcherWG.Add(2)
	go func() {
		defer u.dispatcherWG.Done()
		u.bufferTasks(dispatcherCtx)
	}()
	go func() {
		defer u.dispatcherWG.Done()
		u.startProgressionDispatcher(dispatcherCtx, maxConcurrency)
	}()

	u.log.Info("usecase started", zap.Int("max_concurrency", maxConcurrency))
	return nil
}

func (u *Usecase) OnStop(_ context.Context) error {
	if u.dispatcherCancel != nil {
		u.dispatcherCancel()
	}
	u.dispatcherWG.Wait()

	u.log.Info("usecase stopped")
	return nil
}
