package api

import (
	"net/http"

	"github.com/emrecanterzi/ping-tracker/internal/app"
	"github.com/emrecanterzi/ping-tracker/internal/middleware"
	"github.com/emrecanterzi/ping-tracker/internal/ws"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup, app *app.App) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	v1 := r.Group("/v1")

	app.AuthHandler.RegisterRoutes(v1)

	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(app.AuthService))
	app.UserHandler.RegisterRoutes(protected)
	app.MonitorHandler.RegisterRoutes(protected)

	go app.Hub.Run()
	v1.GET("/ws", func(c *gin.Context) {
		ws.ServeWS(app.Hub, app.AuthService, c)
	})
}
