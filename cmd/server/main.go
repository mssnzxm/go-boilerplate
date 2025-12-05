package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"go-boilerplate/internal/config"
	"go-boilerplate/internal/database"
	"go-boilerplate/internal/handlers"
	"go-boilerplate/internal/logger"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/service"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("./configs")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 验证配置
	if err := config.ValidateConfig(cfg); err != nil {
		fmt.Printf("Invalid config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	logConfig := logger.Config{
		Level:      cfg.Logger.Level,
		Format:     cfg.Logger.Format,
		Output:     cfg.Logger.Output,
		MaxSize:    cfg.Logger.MaxSize,
		MaxBackups: cfg.Logger.MaxBackups,
		MaxAge:     cfg.Logger.MaxAge,
		Compress:   cfg.Logger.Compress,
	}
	log := logger.NewLogger(logConfig)

	log.LogInfo("Starting Go Boilerplate application", map[string]interface{}{
		"name":        cfg.App.Name,
		"version":     cfg.App.Version,
		"environment": cfg.App.Environment,
	})

	// 连接数据库
	db, err := database.NewDatabase(&cfg.Database, log)
	if err != nil {
		log.LogError(err, "Failed to connect to database")
		os.Exit(1)
	}
	defer db.Close()

	// 创建数据库表
	if err := db.CreateTable(); err != nil {
		log.LogError(err, "Failed to create database tables")
		os.Exit(1)
	}

	// 初始化中间件
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWT.Secret)
	requestLogger := middleware.NewRequestLogger(log)
	recovery := middleware.NewRecovery(log)

	// 初始化服务
	userService := service.NewUserService(db, log, authMiddleware)

	// 初始化处理器
	userHandler := handlers.NewUserHandler(userService, log)
	healthHandler := handlers.NewHealthHandler(db, log)

	// 设置Gin模式
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由器
	router := gin.New()

	// 添加全局中间件
	router.Use(recovery.Middleware())
	router.Use(requestLogger.Middleware())
	router.Use(middleware.CORS())
	router.Use(log.GinMiddleware())

	// 健康检查路由（不需要认证）
	router.GET("/health", healthHandler.Check)
	router.GET("/ready", healthHandler.Readiness)
	router.GET("/live", healthHandler.Liveness)

	// API版本1路由组
	v1 := router.Group("/api/v1")
	{
		// 认证路由
		auth := v1.Group("/auth")
		{
			auth.POST("/login", userHandler.Login)
			auth.GET("/profile", authMiddleware.RequireAuth(), userHandler.GetProfile)
		}

		// 用户路由
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", authMiddleware.RequireAuth(), userHandler.UpdateUser)
			users.DELETE("/:id", authMiddleware.RequireAuth(), userHandler.DeleteUser)
		}
	}

	// 创建HTTP服务器
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// 启动服务器
	go func() {
		log.LogInfo("Server starting", map[string]interface{}{
			"port": cfg.Server.Port,
			"mode": cfg.Server.Mode,
		})

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.LogError(err, "Failed to start server")
			os.Exit(1)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.LogInfo("Server shutting down...")

	// 设置关闭超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 优雅关闭服务器
	if err := server.Shutdown(ctx); err != nil {
		log.LogError(err, "Server forced to shutdown")
		os.Exit(1)
	}

	log.LogInfo("Server exited")
}
