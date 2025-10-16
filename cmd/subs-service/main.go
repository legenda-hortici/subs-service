package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/legenda-hortici/subs-service/internal/api"
	"github.com/legenda-hortici/subs-service/internal/config"
	"github.com/legenda-hortici/subs-service/internal/handlers"
	"github.com/legenda-hortici/subs-service/internal/repository"
	"github.com/legenda-hortici/subs-service/internal/service"
	sugar "github.com/legenda-hortici/subs-service/pkg/logger"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

const (
	envLocal = "local"
	envInfo  = "info"
	envDebug = "debug"
	envWarn  = "warn"
	envError = "error"
)

// docker-compose up --build -d // поднятие сервиса, бд и админки

// генерация swagger
//  swag init --generalInfo cmd/subs-service/main.go --output docs --parseDependency --parseInternal

// http://localhost:8000/swagger/index.html // документация swagger

// @title Subscriptions API
// @version 1.0
// @description API for managing subscriptions.
// @host localhost:8000
// @BasePath /api
func main() {
	cfg := config.MustConfig()

	logger := setupTrace(cfg.Env)
	logger.Infof("starting subs-service...")

	ctx := context.Background()

	err := repository.ApplyMigrations(&cfg.Database, logger)
	if err != nil {
		logger.Fatal("failed to apply migrations: ", err)
	}

	repo, err := repository.NewRepository(ctx, &cfg.Database, logger)
	if err != nil {
		logger.Fatal(err)
	}
	service := service.NewService(repo)
	routes := handlers.NewHandlers(ctx, service, logger)

	app := api.NewRouter(&api.Router{
		Handlers: routes,
	})

	go func() {
		logger.Infof("starting server on port: %s", cfg.HTTPServer.Port)
		if err = app.Listen(":" + cfg.HTTPServer.Port); err != nil {
			logger.Fatal(errors.Wrap(err, "error starting server"))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	defer repo.Close()

	logger.Info("shutting down server gracefully")
}

func setupTrace(env string) *zap.SugaredLogger {
	switch env {
	case envLocal:
		zapLog, err := sugar.NewLogger("info")
		if err != nil {
			panic(err)
		}
		return zapLog
	case envInfo:
		zapLog, err := sugar.NewLogger("info")
		if err != nil {
			panic(err)
		}
		return zapLog
	case envDebug:
		zapLog, err := sugar.NewLogger("debug")
		if err != nil {
			panic(err)
		}
		return zapLog
	case envWarn:
		zapLog, err := sugar.NewLogger("warn")
		if err != nil {
			panic(err)
		}
		return zapLog
	case envError:
		zapLog, err := sugar.NewLogger("error")
		if err != nil {
			panic(err)
		}
		return zapLog
	}
	return nil
}
