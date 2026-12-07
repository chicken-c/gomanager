package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/gomanager/gomanager/internal/config"
	"github.com/gomanager/gomanager/internal/router"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/database"
	"github.com/gomanager/gomanager/pkg/logger"
	"github.com/gomanager/gomanager/pkg/storage"
)

// @title GoManager 后台管理系统 API
// @version 1.0.0
// @description 基于 Go + Gin + GORM + MySQL + Redis 构建的生产级后台管理系统接口文档（完整覆盖 P0/P1/P2 模块）。
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description 输入格式：Bearer <access_token>
func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "配置文件路径（默认按 APP_ENV 自动加载）")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.Init(cfg.Log)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init logger failed: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatal("connect database failed", zap.Error(err))
	}
	sqlDB, _ := db.DB()

	var appCache cache.Cache
	if cfg.Redis.Enabled {
		redisCache, err := cache.NewRedisCache(cfg.Redis)
		if err != nil {
			log.Fatal("connect redis failed", zap.Error(err))
		}
		appCache = redisCache
	} else {
		log.Warn("redis disabled by config, falling back to in-memory cache")
		appCache = cache.NewMemoryCache()
	}

	store, err := storage.New(cfg.Storage)
	if err != nil {
		log.Fatal("init storage failed", zap.Error(err))
	}

	app := router.Build(cfg, db, appCache, store)

	// 启动内置 Cron 动态调度器
	if err := app.Scheduler.Start(context.Background()); err != nil {
		log.Warn("start cron scheduler failed", zap.Error(err))
	}

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           app.Engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("GoManager HTTP server starting",
			zap.String("env", cfg.App.Env),
			zap.Int("port", cfg.App.Port),
			zap.String("storage", store.Driver()),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server listen failed", zap.Error(err))
		}
	}()

	// 监听系统信号执行优雅停机：先停 HTTP Server，再停 Cron 调度器，最后关闭 DB/Redis
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info("shutdown signal received, draining connections", zap.String("signal", sig.String()))

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.App.ShutdownTimeoutSeconds)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("http server shutdown error", zap.Error(err))
	}

	log.Info("stopping cron scheduler")
	app.Scheduler.Stop()

	if appCache != nil {
		_ = appCache.Close()
	}
	if sqlDB != nil {
		_ = sqlDB.Close()
	}
	log.Info("GoManager exited cleanly")
}
