package server

import (
	ginServer "ar-progression/internal/delivery/server/gin"
	"ar-progression/internal/delivery/server/gin/middleware"
	"context"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

// InterfaceProgressionServer — интерфейс для progression handler
type InterfaceProgressionServer interface {
	EnqueueTask(c *gin.Context)
	ListTasks(c *gin.Context)
	OnStart(_ context.Context) error
	OnStop(_ context.Context) error
}

// InterfaceServer — агрегатор всех серверных интерфейсов
type InterfaceServer interface {
	InterfaceProgressionServer
}

type Server struct {
	InterfaceServer
}

func New() fx.Option {
	var _ InterfaceServer = (*ginServer.Server)(nil)
	var _ middleware.InterfaceMiddleware = (*middleware.Middleware)(nil)
	return fx.Options(
		middleware.Module(),
		fx.Provide(func(mdl *middleware.Middleware) middleware.InterfaceMiddleware {
			return mdl
		}),
		ginServer.Module(),
		fx.Provide(func(s *ginServer.Server) InterfaceServer {
			return s
		}),
	)
}
