package middleware

import (
	"ar-progression/config"
	"context"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type InterfaceMiddleware interface {
	CORSMiddleware(c *gin.Context)
}
type Middleware struct {
	cfg *config.Config
	log *zap.Logger
}

func New(cfg *config.Config, log *zap.Logger) (*Middleware, error) {
	return &Middleware{
		cfg: cfg,
		log: log,
	}, nil
}
func (s *Middleware) OnStart(_ context.Context) error {

	return nil
}

func (s *Middleware) OnStop(_ context.Context) error {

	return nil
}

func Module() fx.Option {
	return fx.Module("Middleware",
		fx.Provide(
			New,
		),
		fx.Invoke(
			func(lc fx.Lifecycle, s *Middleware) {
				lc.Append(fx.Hook{
					OnStart: s.OnStart,
					OnStop:  s.OnStop,
				})
			},
		),
		fx.Decorate(func(log *zap.Logger) *zap.Logger {
			return log.Named("server")
		}),
	)
}
