package main

import (
	"URLShortener/internal/application/service"
	"URLShortener/internal/infrastructure/config"
	httpinfra "URLShortener/internal/infrastructure/httphandler"
	redis "URLShortener/internal/infrastructure/redis"
	"URLShortener/internal/infrastructure/repository"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	wbfredis "github.com/wb-go/wbf/redis"
	"github.com/wb-go/wbf/zlog"
)

func main() {
	zlog.InitConsole()
	if err := run(); err != nil {
		zlog.Logger.Fatal().Err(err).Msg("run failed")
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	appLogger := logger.NewZerologAdapter("url-shortener", os.Getenv("APP_ENV"))

	db, err := pgxdriver.New(cfg.Database.URL, appLogger)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer db.Close()

	redisClient, err := wbfredis.Connect(wbfredis.Options{
		Address:   cfg.Redis.Addr,
		Password:  cfg.Redis.Password,
		MaxMemory: "100mb",
		Policy:    "allkeys-lru",
	})
	if err != nil {
		zlog.Logger.Warn().Err(err).Msg("redis connect failed, cache disabled")
	}

	linkRepo := repository.NewLinkRepository(db)
	clickRepo := repository.NewClickRepository(db)
	linkCache := redis.NewLinkCache(redisClient)

	linkSvc := service.NewLinkService(linkRepo, linkCache)
	analyticsSvc := service.NewAnalyticsService(linkRepo, clickRepo)

	handler := httpinfra.New(linkSvc, analyticsSvc)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err = runServer(ctx, cfg, handler); err != nil {
		return fmt.Errorf("server: %w", err)
	}

	return nil
}

func runServer(ctx context.Context, cfg *config.Config, handler *httpinfra.Handler) error {
	engine := ginext.New(cfg.HTTP.GinMode)
	engine.Use(ginext.Logger(), ginext.Recovery())

	httpinfra.RegisterHandlers(engine.Engine, handler)
	engine.Engine.StaticFile("/", "/app/frontend/index.html")
	engine.Engine.Static("/static", "/app/frontend")

	errCh := make(chan error, 1)
	go func() {
		zlog.Logger.Info().Str("addr", cfg.HTTP.Addr).Msg("server starting")
		errCh <- engine.Run(cfg.HTTP.Addr)
	}()

	select {
	case <-ctx.Done():
		zlog.Logger.Info().Msg("server shutting down")
		return nil
	case err := <-errCh:
		return err
	}
}
