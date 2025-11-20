package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"exobrain/backend/internal/api"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/trigger"

	"github.com/joho/godotenv"
)

func init() {
	loadDotEnv()
}

func loadDotEnv() {
	// 尝试多条路径，兼容你在仓库根目录/ backend 目录下运行
	paths := []string{".env", "backend/.env", "../.env", "../../.env"}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Overload(p) // 开发环境可覆盖已有环境变量
			log.Printf("[dotenv] loaded %s", p)
			return
		}
	}
	log.Printf("[dotenv] no .env file found (will only use OS env)")
}

func main() {
	// 初始化日志系统
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	if err := logger.Init(env); err != nil {
		log.Fatalf("logger init error: %v", err)
	}
	defer logger.Sync()

	logger.Info("starting exobrain server", logger.String("env", env))

	cfg := config.New()
	if err := db.Init(cfg); err != nil {
		logger.Fatal("db connect error", logger.ErrorField(err))
	}
	if err := models.AutoMigrate(db.DB()); err != nil {
		logger.Fatal("migrate error", logger.ErrorField(err))
	}
	// 迁移图谱相关表
	if err := models.AutoMigrateGraph(db.DB()); err != nil {
		logger.Fatal("graph migrate error", logger.ErrorField(err))
	}
	if err := models.AutoMigrateKnowledge(db.DB()); err != nil {
		logger.Fatal("knowledge migrate error", logger.ErrorField(err))
	}
	// 迁移工作流相关表
	if err := models.AutoMigrateWorkflow(db.DB()); err != nil {
		logger.Fatal("workflow migrate error", logger.ErrorField(err))
	}
	// 迁移推送相关表
	if err := models.AutoMigratePush(db.DB()); err != nil {
		logger.Fatal("push migrate error", logger.ErrorField(err))
	}

	// 启动定时任务调度器
	if err := trigger.InitScheduler(db.DB()); err != nil {
		logger.Warn("定时任务调度器启动失败", logger.ErrorField(err))
	}

	// 启动事件触发器
	if err := trigger.InitEventTrigger(db.DB()); err != nil {
		logger.Warn("事件触发器启动失败", logger.ErrorField(err))
	}

	// 启动条件触发器
	if err := trigger.InitConditionTrigger(db.DB()); err != nil {
		logger.Warn("条件触发器启动失败", logger.ErrorField(err))
	}

	r := api.BuildRouter(cfg)
	addr := ":" + cfg.AppPort

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
		// 设置超时时间
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 在goroutine中启动服务器
	go func() {
		logger.Info("exobrain API listening", logger.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server start error", logger.ErrorField(err))
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	// signal.Notify会捕获这些信号
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("server shutting down...")

	// 给服务器5秒时间来完成现有请求
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", logger.ErrorField(err))
	}

	logger.Info("server exited")
}
