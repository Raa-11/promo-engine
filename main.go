package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"promo-engine/business/ratelimiter"
	"promo-engine/business/voucher_service"
	"promo-engine/conf"
	"promo-engine/presentation"
	claimRepo "promo-engine/repository/claim"
	"promo-engine/repository/transaction_manager"
	voucherRepo "promo-engine/repository/voucher"
)

func main() {
	var configFileName string
	flag.StringVar(&configFileName, "c", "config.yml", "Config file name")
	flag.Parse()

	cfg := loadConfig(configFileName)

	conf.SetupLogger(conf.LoggerConfig{
		Name:     cfg.App.Name,
		Mode:     cfg.App.Mode,
		LogLevel: cfg.App.LogLevel,
		LogDir:   cfg.App.LogDir,
	})

	ctx := context.Background()

	db, err := conf.NewDatabasePool(ctx, cfg.DB.ConnStr(), int32(cfg.DB.ConnMax), int32(cfg.DB.ConnMin), cfg.DB.ConnLifetime)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if cfg.DB.MigratePath != "" && cfg.DB.MigrateMode != "" {
		if err := conf.DatabaseMigrate(cfg.DB.ConnStr(), cfg.DB.MigratePath, cfg.DB.MigrateMode, cfg.DB.MigrateVersion); err != nil {
			slog.Error("failed to migrate database", "error", err)
			os.Exit(1)
		}
	}

	txManager := transaction_manager.New(db)
	voucherRepository := voucherRepo.New(db)
	claimRepository := claimRepo.New(db)

	voucherSvc := voucher_service.New(voucherRepository, claimRepository, txManager)

	httpServer, err := presentation.NewPresenter(presentation.PresenterConfig{
		Port:         cfg.App.Port,
		RateLimiter:  ratelimiter.New(5, time.Minute),
		DocsUser:     cfg.App.DocsUser,
		DocsPassword: cfg.App.DocsPassword,
		Dependency: &presentation.Dependency{
			VoucherService: voucherSvc,
		},
	})
	if err != nil {
		slog.Error("failed to create presenter", "error", err)
		os.Exit(1)
	}

	go func(svr *http.Server) {
		if err := svr.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server stopped unexpectedly", "error", err)
		}
	}(httpServer)

	slog.Info("server started", "port", cfg.App.Port, "env", cfg.App.Mode)

	wait := gracefulShutdown(ctx, 30*time.Second, map[string]operation{
		"db": func(ctx context.Context) error {
			db.Close()
			return nil
		},
		"server": func(ctx context.Context) error {
			return httpServer.Shutdown(ctx)
		},
	})
	<-wait
}
