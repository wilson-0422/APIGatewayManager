package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/apigateway-manager/config"
	"github.com/apigateway-manager/database"
	"github.com/apigateway-manager/handlers"
	"github.com/apigateway-manager/middleware"
	"github.com/apigateway-manager/seed"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	database.Init(cfg.DatabaseDSN)
	defer database.Close()

	seed.Run(database.DB)

	r := gin.Default()

	store := cookie.NewStore([]byte(cfg.SessionKey))
	r.Use(sessions.Sessions("apigateway_session", store))

	r.Use(middleware.CORS())

	r.Static("/static", "./static")

	r.SetFuncMap(map[string]interface{}{
		"appName": func() string { return cfg.AppName },
		"add":     func(a, b int) int { return a + b },
		"sub":     func(a, b int) int { return a - b },
	})

	r.LoadHTMLGlob("templates/**/*")

	authHandler := handlers.NewAuthHandler()
	serviceHandler := handlers.NewServiceHandler()
	routeHandler := handlers.NewRouteHandler()
	apiKeyHandler := handlers.NewAPIKeyHandler()
	rateLimitHandler := handlers.NewRateLimitHandler()
	pluginHandler := handlers.NewPluginHandler()
	logHandler := handlers.NewLogHandler()
	dashboardHandler := handlers.NewDashboardHandler()

	r.GET("/login", authHandler.LoginPage)
	r.POST("/login", authHandler.Login)
	r.GET("/logout", authHandler.Logout)

	authorized := r.Group("/")
	authorized.Use(middleware.AuthRequired())
	{
		authorized.GET("/", dashboardHandler.Index)

		services := authorized.Group("/services")
		{
			services.GET("/", serviceHandler.List)
			services.GET("/create", serviceHandler.CreatePage)
			services.POST("/create", serviceHandler.Create)
			services.GET("/:id", serviceHandler.Detail)
			services.GET("/:id/edit", serviceHandler.EditPage)
			services.POST("/:id/edit", serviceHandler.Update)
			services.POST("/:id/delete", serviceHandler.Delete)
			services.POST("/:id/toggle", serviceHandler.ToggleStatus)
		}

		routes := authorized.Group("/routes")
		{
			routes.GET("/", routeHandler.List)
			routes.GET("/create", routeHandler.CreatePage)
			routes.POST("/create", routeHandler.Create)
			routes.GET("/:id", routeHandler.Detail)
			routes.GET("/:id/edit", routeHandler.EditPage)
			routes.POST("/:id/edit", routeHandler.Update)
			routes.POST("/:id/delete", routeHandler.Delete)
			routes.POST("/:id/toggle", routeHandler.ToggleStatus)
		}

		apiKeys := authorized.Group("/api-keys")
		{
			apiKeys.GET("/", apiKeyHandler.List)
			apiKeys.GET("/create", apiKeyHandler.CreatePage)
			apiKeys.POST("/create", apiKeyHandler.Create)
			apiKeys.POST("/:id/delete", apiKeyHandler.Delete)
			apiKeys.POST("/:id/toggle", apiKeyHandler.ToggleStatus)
		}

		rateLimits := authorized.Group("/rate-limits")
		{
			rateLimits.GET("/", rateLimitHandler.List)
			rateLimits.GET("/create", rateLimitHandler.CreatePage)
			rateLimits.POST("/create", rateLimitHandler.Create)
			rateLimits.POST("/:id/delete", rateLimitHandler.Delete)
			rateLimits.POST("/:id/toggle", rateLimitHandler.ToggleStatus)
		}

		plugins := authorized.Group("/plugins")
		{
			plugins.GET("/", pluginHandler.List)
			plugins.GET("/create", pluginHandler.CreatePage)
			plugins.POST("/create", pluginHandler.Create)
			plugins.POST("/:id/delete", pluginHandler.Delete)
			plugins.POST("/:id/toggle", pluginHandler.ToggleStatus)
		}

		logs := authorized.Group("/logs")
		{
			logs.GET("/", logHandler.List)
			logs.GET("/:id", logHandler.Detail)
		}
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.ServerPort)
		log.Printf("API网关管理平台启动，监听端口 %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	<-sigChan
	log.Println("服务正在关闭...")
}