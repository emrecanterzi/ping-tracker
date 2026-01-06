package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/emrecanterzi/ping-tracker/internal/api"
	"github.com/emrecanterzi/ping-tracker/internal/app"
	"github.com/emrecanterzi/ping-tracker/internal/auth"
	"github.com/emrecanterzi/ping-tracker/internal/config"
	"github.com/emrecanterzi/ping-tracker/internal/monitor"
	"github.com/emrecanterzi/ping-tracker/internal/storage"
	"github.com/emrecanterzi/ping-tracker/internal/user"
	"github.com/emrecanterzi/ping-tracker/internal/worker"
	"github.com/emrecanterzi/ping-tracker/internal/ws"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	pool, err := storage.ConnectPostgres(ctx, cfg.DBConnString)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	r := gin.Default()
	r.SetTrustedProxies([]string{"127.0.0.1", "http://localhost:3000"})
	r.Use(cors.Default())

	hub := ws.NewHub()

	userRepo := user.NewPostgresUserRepository(pool)
	userService := user.NewUserService(userRepo)
	userHandler := user.NewUserHandler(userService)

	authService := auth.NewJWTAuthService(userRepo, cfg.JWT_SECRET)
	authHandler := auth.NewAuthHandler(authService)

	monitorRepo := monitor.NewPostgresMonitorRepository(pool)
	monitorService := monitor.NewMonitorService(monitorRepo)
	monitorHandler := monitor.NewMonitorHandler(monitorService)

	app := app.NewApp(ctx, pool, cfg, authService, authHandler, userHandler, monitorHandler, hub)
	api.RegisterRoutes(r.Group("/api"), app)

	go func() {
		if err := r.Run(":" + cfg.PORT); err != nil {
			panic(err)
		}
	}()

	jobQueue := make(chan *worker.Job)
	workerPool := worker.NewWorkerPool(ctx, cfg.WorkerPoolSize, jobQueue, monitorRepo, hub)
	scheduler := worker.NewScheduler(ctx, jobQueue, workerPool, monitorRepo)

	if err := monitorRepo.CleanUpStaleMonitors(ctx, 5); err != nil {
		fmt.Printf("Error cleaning up stale monitors: %v\n", err)
	}

	go workerPool.Start()
	go scheduler.Start()

	<-signalChan
	fmt.Println("Shutting down gracefully...")
	cancel()
}
