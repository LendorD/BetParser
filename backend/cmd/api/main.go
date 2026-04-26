package main

import (
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/config"
	deliveryhttp "github.com/lendor/betparser/backend/internal/delivery/http"
	"github.com/lendor/betparser/backend/internal/parser/liquipedia"
	"github.com/lendor/betparser/backend/internal/parser/opendota"
	"github.com/lendor/betparser/backend/internal/predictor"
	"github.com/lendor/betparser/backend/internal/repository/postgres"
	"github.com/lendor/betparser/backend/internal/service"
	"github.com/lendor/betparser/backend/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to create db pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	teamRepo := postgres.NewTeamRepo(pool)
	tournamentRepo := postgres.NewTournamentRepo(pool)
	matchRepo := postgres.NewMatchRepo(pool)
	heroRepo := postgres.NewHeroRepo(pool)
	draftRepo := postgres.NewDraftRepo(pool)
	predictionRepo := postgres.NewPredictionRepo(pool)
	statsRepo := postgres.NewStatsRepo(pool)

	openDotaClient := opendota.NewClient(cfg.OpenDotaBaseURL, cfg.OpenDotaAPIKey, nil)
	liquipediaClient := liquipedia.NewClient("", nil)
	syncUC := usecase.NewSyncUseCase(openDotaClient, liquipediaClient, teamRepo, tournamentRepo, matchRepo, heroRepo, draftRepo, logger)
	catalogUC := usecase.NewCatalogUseCase(teamRepo, matchRepo, heroRepo)
	statsUC := usecase.NewStatsUseCase(draftRepo)
	predictionUC := usecase.NewPredictionUseCase(teamRepo, matchRepo, statsRepo, predictionRepo, predictor.NewSimplePredictor())

	if cfg.EnableScheduler {
		service.NewScheduler(cfg.SyncInterval, func(ctx context.Context) error {
			_, err := syncUC.SyncOpenDota(ctx, usecase.SyncOpenDotaRequest{})
			return err
		}, logger).Start(ctx)
		logger.Info("scheduler enabled", "interval", cfg.SyncInterval.String())
	}

	server := &nethttp.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           deliveryhttp.NewRouter(deliveryhttp.NewHandler(catalogUC, predictionUC, statsUC, syncUC)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("http server started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("http server stopped")
}
