package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"go-homepage/internal/config"
	"go-homepage/internal/server"
	"go-homepage/internal/widgets"
)

func main() {
	var (
		addr       = flag.String("addr", ":8080", "HTTP 监听地址")
		cfgPath    = flag.String("config", "config.yaml", "配置文件路径")
		dataDir    = flag.String("data", "./data", "数据目录（自定义 CSS、缓存等）")
		pluginsDir = flag.String("plugins", "./plugins", "Python 插件目录（不存在则跳过）")
		pythonBin  = flag.String("python", "python3", "Python 解释器路径")
		verbose    = flag.Bool("v", false, "输出调试日志")
		showVer    = flag.Bool("version", false, "打印版本号后退出")
	)
	flag.Parse()

	if *showVer {
		fmt.Println("go-homepage", server.Version)
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: map[bool]slog.Level{true: slog.LevelDebug, false: slog.LevelInfo}[*verbose],
	}))
	slog.SetDefault(logger)

	if err := os.MkdirAll(*dataDir, 0o755); err != nil {
		logger.Error("创建数据目录失败", "dir", *dataDir, "err", err)
		os.Exit(1)
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Error("加载配置失败", "config", *cfgPath, "err", err)
		os.Exit(1)
	}

	reg := widgets.NewRegistry(widgets.All()...)
	for _, p := range widgets.ClientPresets() {
		reg.AddClientPreset(p)
	}

	plugins, pluginErrs := widgets.LoadPlugins(*pluginsDir, *pythonBin)
	for _, err := range pluginErrs {
		logger.Warn("插件加载失败", "err", err)
	}
	for _, p := range plugins {
		if err := reg.AddWidget(p); err != nil {
			logger.Warn("插件注册失败", "type", p.Type(), "err", err)
		}
	}
	if len(plugins) > 0 {
		logger.Info("Python 插件已加载", "count", len(plugins), "dir", *pluginsDir)
	}

	if err := cfg.Validate(reg.Types()); err != nil {
		logger.Error("配置校验失败", "err", err)
		os.Exit(1)
	}

	srv := server.New(*cfgPath, *dataDir, cfg, reg, logger)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	reg.StartJanitor(ctx)

	go func() {
		abs, _ := filepath.Abs(*cfgPath)
		logger.Info("go-homepage 已启动", "addr", *addr, "config", abs, "data", *dataDir)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP 服务异常退出", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("正在关闭…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error("关闭服务失败", "err", err)
	}
	logger.Info("已退出")
}
