package main
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/DotNetAge/gorag-server/internal/config"
	"github.com/DotNetAge/gorag-server/internal/service"
	"go.uber.org/zap"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "configs/default.yaml", "配置文件路径")
	showVersion := flag.Bool("version", false, "显示版本信息")
	flag.Parse()

	if *showVersion {
		fmt.Printf("GoRAG Server %s\n", Version)
		fmt.Printf("Build: %s\n", BuildTime)
		fmt.Printf("Git: %s\n", GitCommit)
		os.Exit(0)
	}

	// 初始化日志
	logger, err := initLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting GoRAG Server",
		zap.String("version", Version),
		zap.String("build_time", BuildTime),
		zap.String("git_commit", GitCommit))

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	logger.Info("Configuration loaded successfully")

	// 创建服务管理器
	serviceManager, err := service.NewManager(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to create service manager", zap.Error(err))
	}

	// 启动服务
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := serviceManager.Start(ctx); err != nil {
		logger.Fatal("Failed to start services", zap.Error(err))
	}

	logger.Info("GoRAG Server started successfully")

	// 等待关闭信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 优雅关闭
	if err := serviceManager.Shutdown(context.Background()); err != nil {
		logger.Error("Failed to shutdown gracefully", zap.Error(err))
	}

	logger.Info("Server stopped")
}

// initLogger 初始化日志
func initLogger() (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}
	
	return config.Build()
}
