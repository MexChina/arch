# ⚙️ Installation
Arch requires Go version 1.25 or higher to run. 

# ⚡️ Quickstart
Here's a basic example to create a simple web server that responds with "Hello, World 👋!" on the root path. This example demonstrates initializing a new Arch app, setting up a route, and starting the server.

```bash
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/MexChina/arch/config"
	"github.com/MexChina/arch/database"
	"github.com/MexChina/arch"
	"github.com/MexChina/archipgeo"
	"github.com/MexChina/arch/logger"
	"github.com/MexChina/arch/middleware"
	"os/signal"
	"syscall"

	"os"

	"golang.org/x/sync/errgroup"
)

var configFile = flag.String("f", "etc/app.dev.yaml", "the config file")

func main() {
	flag.Parse()

	// 1. 加载配置
	cfg, err := config.Load(*configFile)
	if err != nil {
		panic(fmt.Sprintf("加载配置失败: %v", err))
	}

	// 2. 初始化日志
	if err := logger.InitLogger(&logger.Config{
		Mode:       cfg.Server.Mode,
		Level:      cfg.Log.Level,
		Path:       cfg.Log.Path,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	}); err != nil {
		panic(fmt.Sprintf("初始化日志失败: %v", err))
	}
	defer logger.Sync()

	// 记录启动信息
	logger.Infow("应用启动", "config", *configFile, "mode", cfg.Server.Mode, "log_level", cfg.Log.Level)

	// 3. 初始化数据库
	db := database.NewMysql(cfg.Database.DSN, cfg.Database.MaxIdleConns, cfg.Database.MaxOpenConns)
	defer func() {
		if err := db.Close(); err != nil {
			logger.Errorf("关闭数据库连接失败: %v", err)
		} else {
			logger.Info("数据库连接已关闭")
		}
	}()
	//初始化地址库
	ipgeo, err := ipgeo.GetInstance()
	if err != nil {
		logger.Errorf("地址库初始化失败：%v", err)
		return
	}
	defer ipgeo.Close()

	// 4. 创建框架实例
	app := arch.New()

	// 全局中间件
	app.Use(middleware.Recovery())

	// 注册业务路由（基础路由）
	router.RegisterBaseRoutes(app)

	// 创建带有取消的上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 使用 errorgroup 管理 goroutine
	g, ctx := errgroup.WithContext(ctx)

	// 5. 启动 fasthttp 服务器
	g.Go(func() error {
		logger.Infow("fasthttp服务器启动", "address", cfg.Server.Addr, "mode", cfg.Server.Mode)
		return app.Run(cfg.Server.Addr)
	})

	// 6. 信号处理
	g.Go(func() error {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		select {
		case <-ctx.Done():
			return nil
		case sig := <-quit:
			logger.Infof("接收到信号: %v, 通知服务器关闭...", sig)
			if err := app.Shutdown(); err != nil {
				logger.Errorf("关闭服务器时出错: %v", err)
			}
			logger.Infof("服务器关闭成功...")
			cancel()
			return nil
		}
	})

	// 等待所有 goroutine 完成
	if err := g.Wait(); err != nil {
		logger.Errorf("应用运行出错: %v", err)
		os.Exit(1)
	}

	logger.Info("应用正常退出")
}

```