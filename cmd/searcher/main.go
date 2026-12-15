package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/simple-seacher/service/internal/app"
	"github.com/simple-seacher/service/internal/config"
	"github.com/simple-seacher/service/internal/logger"
)

func main() {
	configPath := flag.String("config-path", "configs/config.yaml", "Please set in the config-path flag the path to config file")
	flag.Parse()
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	//Inits logger
	logger, err := logger.GetLogger(cfg.Env)
	if err != nil {
		log.Fatalf("Error init logger: %s", err.Error())
	}
	logger.Info("Start service: init logger complete")

	//Inints app
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	a, err := app.NewApp(ctx, cfg, logger)
	if err != nil {
		logger.Error("Error init app", "error", err)
		os.Exit(1)
	}
	logger.Info("Start service: init app complete")

	//Runs app
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("Server starting", "address", cfg.Server.Addr)
		if err := a.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	//Context stop listener
	exitCode := 0
	select {
	case <-ctx.Done():
		logger.Info("Shutdown requested", "reason", ctx.Err())
	case err := <-serverErr:
		logger.Error("Server error", "err", err)
		exitCode = 1
	}
	stop()

	//Stops app
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	if err := a.Shutdown(shutdownCtx); err != nil {
		cancel()
		logger.Error("Graceful shutdown failed", "err", err)
		exitCode = 1
	}
	cancel()

	logger.Info("Server stopped")
	os.Exit(exitCode)
}
