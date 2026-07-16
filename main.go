package main

import (
	"FinFlow/internal/config"
	"FinFlow/internal/ledger/app"
	"FinFlow/internal/ledger/infra/idgen"
	"FinFlow/internal/ledger/infra/memory"
	pgxinfra "FinFlow/internal/ledger/infra/pgx"
	"FinFlow/internal/ledger/transport/rest"
	"FinFlow/internal/platform/postgres"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		logger.Error("fatal", slog.Any("err", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	uow, cleanup, err := buildUnitOfWork(ctx, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	service := app.NewLedgerService(uow, idgen.UUIDGenerator{})
	handler := rest.NewHandler(service, nil)
	router := rest.NewRouter(handler)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("http server listening", slog.String("addr", cfg.HTTPAddr), slog.String("storage", string(cfg.Storage)))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-serverErr:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}

func buildUnitOfWork(ctx context.Context, cfg config.Config) (app.UnitOfWork, func(), error) {
	switch cfg.Storage {
	case config.StorageMemory:
		accounts := memory.NewAccountRepository()
		txns := memory.NewTransactionRepository()
		return memory.NewUnitOfWork(accounts, txns), func() {}, nil

	case config.StoragePostgres:
		if cfg.AutoMigrate {
			slog.Info("running migrations")
			if err := postgres.RunMigrations(cfg.DatabaseURL, migrationsFS); err != nil {
				return nil, nil, err
			}
		}

		pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, nil, err
		}
		return pgxinfra.NewUnitOfWork(pool), pool.Close, nil

	default:
		return nil, nil, errors.New("unsupported storage")
	}
}
