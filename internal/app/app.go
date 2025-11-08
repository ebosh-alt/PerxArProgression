package app

import (
	"ar-progression/config"
	"ar-progression/internal/delivery/server"
	"ar-progression/internal/repository"
	"ar-progression/internal/usecase"
	"context"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func New(maxConcurrencyOverride int) *fx.App {
	return fx.New(
		fx.Provide(
			context.Background,
			config.NewConfig,
			zap.NewDevelopment,
		),
		fx.Decorate(func(cfg *config.Config) *config.Config {
			if maxConcurrencyOverride > 0 {
				cfg.Server.MaxConcurrency = maxConcurrencyOverride
			}
			return cfg
		}),

		repository.New("memory"),
		usecase.New(),
		server.New(),

		fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: log}
		}),
	)
}
