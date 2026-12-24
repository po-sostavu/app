package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/infrastructure/openai"
	ledgerdb "github.com/po-sostavu/app/apps/api/internal/analysis/infrastructure/postgres"
	analysishttp "github.com/po-sostavu/app/apps/api/internal/analysis/transport/http"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
	catalogdb "github.com/po-sostavu/app/apps/api/internal/catalog/infrastructure/postgres"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
	"github.com/po-sostavu/app/apps/api/internal/platform/lifecycle"
	"github.com/po-sostavu/app/apps/api/internal/platform/postgres"
	"github.com/po-sostavu/app/apps/api/internal/tracking/infrastructure/posthog"
)

func main() {
	os.Exit(run())
}

func run() int {
	flags := flag.NewFlagSet("api", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	envFile := flags.String("env-file", "", "explicit local env file (existing environment takes priority)")
	bootstrapLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stdout)
			flags.PrintDefaults()
			return 0
		}
		bootstrapLogger.Error("Invalid command arguments", "code", "invalid_arguments")
		return 1
	}
	if flags.NArg() != 0 {
		bootstrapLogger.Error("Unexpected command arguments", "code", "invalid_arguments")
		return 1
	}
	if err := config.LoadEnvFile(*envFile); err != nil {
		bootstrapLogger.Error("Configuration failed", "code", "invalid_env_file", "reason", err.Error())
		return 1
	}
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	cfg, err := config.Load(signalCtx)
	if err != nil {
		bootstrapLogger.Error("Configuration failed", "code", "invalid_configuration", "reason", err.Error())
		return 1
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	db, err := postgres.Open(signalCtx, cfg.Database)
	if err != nil {
		logger.Error("PostgreSQL startup check failed", "code", "database_unavailable")
		return 1
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Warn("PostgreSQL pool close failed", "code", "database_close_failed")
		}
	}()
	requestCtx, stopRequests := context.WithCancel(context.Background())
	defer stopRequests()
	app := httpserver.New(requestCtx, cfg.HTTP, db, cfg.Database.QueryTimeout, logger)
	store := ledgerdb.Ledger{DB: db, Timeout: cfg.Database.QueryTimeout}
	ledger := command.Ledger{Store: store}
	if analytics := posthog.New(cfg.PostHogHost, cfg.PostHogToken, logger); analytics != nil {
		defer analytics.Close()
		ledger.Events = analytics
		analysishttp.RegisterAnalytics(app, ledger, analytics)
	} else {
		analysishttp.RegisterAnalytics(app, ledger, nil)
	}
	analysishttp.RegisterGuest(app, ledger)
	analysishttp.RegisterProfiles(app, command.Profiles{Store: store, Identity: command.DemoIdentity{}})
	commonStore := ledgerdb.Common{DB: db, Timeout: cfg.Database.QueryTimeout}
	client := openai.New(cfg.AI)
	shared := command.Shared{Store: commonStore, Model: client}
	catalog := query.Catalog{Source: catalogdb.Catalog{DB: db}}
	personal := command.Personal{Shared: shared, Catalog: catalog, Model: client}
	jobs := command.NewJobs(ledger, client, personal, ledgerdb.Capacity{DB: db, Timeout: cfg.Database.QueryTimeout})
	analysishttp.RegisterChecks(app, jobs, ledger)
	defer func() {
		if err := jobs.Shutdown(6 * time.Second); err != nil {
			logger.Warn("Analysis shutdown deadline exceeded", "code", "analysis_shutdown_timeout")
		}
	}()
	stopCleanup := cleanExpired(signalCtx, store, commonStore, logger)
	defer stopCleanup()
	if err := lifecycle.Run(signalCtx, app, cfg.HTTP.Addr, cfg.HTTP.ShutdownTimeout, stopRequests, logger); err != nil {
		logger.Error("API stopped with an error", "code", "runtime_failed", "reason", err.Error())
		return 1
	}
	return 0
}

func cleanExpired(root context.Context, store ledgerdb.Ledger, common ledgerdb.Common, logger *slog.Logger) func() {
	ctx, cancel := context.WithCancel(root)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if err := store.Sweep(ctx); err != nil && ctx.Err() == nil {
					logger.Warn("Guest data cleanup postponed", "code", "cleanup_failed")
				}
				if err := common.Sweep(ctx); err != nil && ctx.Err() == nil {
					logger.Warn("Shared analysis cleanup postponed", "code", "common_cleanup_failed")
				}
			}
		}
	}()
	return func() { cancel(); <-done }
}
