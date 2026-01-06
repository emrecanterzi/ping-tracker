package app

import (
	"context"

	"github.com/emrecanterzi/ping-tracker/internal/auth"
	"github.com/emrecanterzi/ping-tracker/internal/config"
	"github.com/emrecanterzi/ping-tracker/internal/monitor"
	"github.com/emrecanterzi/ping-tracker/internal/user"
	"github.com/emrecanterzi/ping-tracker/internal/ws"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	ctx            context.Context
	pool           *pgxpool.Pool
	config         *config.Config
	AuthService    *auth.JWTAuthService
	AuthHandler    *auth.AuthHandler
	UserHandler    *user.UserHandler
	MonitorHandler *monitor.MonitorHandler
	Hub            *ws.Hub
}

func NewApp(ctx context.Context, pool *pgxpool.Pool, config *config.Config, authService *auth.JWTAuthService, authHandler *auth.AuthHandler, userHandler *user.UserHandler, monitorHandler *monitor.MonitorHandler, hub *ws.Hub) *App {
	return &App{
		ctx:            ctx,
		pool:           pool,
		config:         config,
		AuthService:    authService,
		AuthHandler:    authHandler,
		UserHandler:    userHandler,
		MonitorHandler: monitorHandler,
		Hub:            hub,
	}
}
