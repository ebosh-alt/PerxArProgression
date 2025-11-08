package gin

import (
	"ar-progression/config"
	_ "ar-progression/internal/delivery/http/docs"
	"ar-progression/internal/delivery/server/gin/middleware"
	"ar-progression/internal/usecase"
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"net/http"
)

// Server — Gin реализация InterfaceProgressionServer
type Server struct {
	log     *zap.Logger
	cfg     *config.Config
	usecase usecase.InterfaceUsecase
	serv    *gin.Engine
	mdl     middleware.InterfaceMiddleware
}

func New(log *zap.Logger, cfg *config.Config, uc usecase.InterfaceUsecase, mdl middleware.InterfaceMiddleware) *Server {
	engine := gin.Default()
	s := &Server{
		log:     log,
		cfg:     cfg,
		usecase: uc,
		serv:    engine,
		mdl:     mdl,
	}
	return s
}

func Module() fx.Option {
	return fx.Module("server",
		fx.Provide(
			New,
		),
		fx.Invoke(
			func(lc fx.Lifecycle, s *Server) {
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

func (s *Server) OnStart(_ context.Context) error {
	s.CreateRoutes()
	s.log.Info("starting HTTP server", zap.String("addr", s.cfg.Server.Host+":"+s.cfg.Server.Port))
	go func() {
		if err := s.serv.Run(s.cfg.Server.Host + ":" + s.cfg.Server.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Fatal("server error", zap.Error(err))
		}
	}()
	return nil
}

func (s *Server) OnStop(_ context.Context) error {
	s.log.Info("shutting down HTTP server")
	return nil
}

func (s *Server) CreateRoutes() {
	s.serv.Use(s.mdl.CORSMiddleware)

	s.serv.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	s.serv.POST("/tasks", s.EnqueueTask)
	s.serv.GET("/tasks", s.ListTasks)
}
