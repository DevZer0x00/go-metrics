// Package app отвечает за инициализацию, запуск и корректное завершение работы
// HTTP-сервера сбора метрик.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go-metrics/internal/config"
	"go-metrics/internal/event"
	"go-metrics/internal/routes"
	"go-metrics/internal/service"
	"go-metrics/internal/service/audit"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
	"resty.dev/v3"
)

// RunServer разбирает конфигурацию сервера из переменных окружения и аргументов командной строки
// и запускает HTTP-сервер.
//
// При отмене переданного контекста ctx выполняется graceful shutdown HTTP-сервера
// с таймаутом 5 секунд и закрытием зависимостей. Возвращает ошибку при сбое инициализации
// или аварийной остановке сервера.
func RunServer(ctx context.Context, environments []string, arguments []string, logger *zerolog.Logger) error {
	cfg, err := config.ParseServerOptions(environments, arguments)
	if err != nil {
		return fmt.Errorf("parse server options: %w", err)
	}

	logger.
		Info().
		Bool("restoreOnStart", cfg.Persistence.File.RestoreOnStart).
		Str("storageFilePath", cfg.Persistence.File.StorageFilePath).
		Str("hashKey", cfg.HeaderHashKey).
		Msg("starting server")

	db, err := sql.Open("pgx", cfg.Persistence.Database.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	storage, err := service.MetricRepositoryFactory(db, cfg.Persistence, logger)
	if err != nil {
		return err
	}

	persister := service.MetricRepositoryPersisterFactory(storage, cfg.Persistence, logger)
	metricsService := service.NewMetricsService(storage, persister, logger)

	err = metricsService.InitPersister(ctx, cfg.Persistence.Interval)
	if err != nil {
		return err
	}
	defer metricsService.Close(ctx)

	dispatcher := event.NewDispatcher(logger)
	if cfg.Audit.FilePath != "" {
		auditFile, err := audit.NewAuditFileMetricUpdateListener(cfg.Audit.FilePath)
		if err != nil {
			return err
		}

		err = dispatcher.AddListener(auditFile)
		if err != nil {
			return err
		}
	}
	if cfg.Audit.URL != "" {
		auditClient := resty.New().SetBaseURL(cfg.Audit.URL)
		defer func(auditClient *resty.Client) {
			err := auditClient.Close()
			if err != nil {
				logger.Error().Err(err).Msg("close audit client")
			}
		}(auditClient)
		auditRemote := audit.NewAuditRemoteMetricUpdateListener(auditClient)

		err = dispatcher.AddListener(auditRemote)
		if err != nil {
			return err
		}
	}

	pinger := service.PingerFactory(db, cfg.Persistence)
	router := routes.NewRouter(dispatcher, metricsService, cfg.HeaderHashKey, pinger, logger)

	server := &http.Server{
		Addr:    cfg.Addr.Addr,
		Handler: router,
	}

	ch := make(chan error)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	for {
		select {
		case <-ctx.Done():
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err = server.Shutdown(shutdownCtx); err != nil {
				logger.Error().Err(err).Msg("shutdown server")
			}

			return nil
		case err = <-ch:
			return err
		}
	}
}
