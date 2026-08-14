// Command api serves the Preloved HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/config"
	"github.com/prelovedpk/preloved/apps/api/internal/httpapi"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/notify"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if err := run(log); err != nil {
		log.Error("shutting down", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pg.Open(ctx, cfg.DatabaseURL, cfg.ReadDatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	// The one place the adapters are chosen. Everything downstream depends on
	// the interface, so swapping the SMS partner is a change to this line.
	channel := notify.LogChannel{Log: log}

	limits := account.DefaultLimits()
	limits.RequestsPerIP = cfg.OtpRequestsPerIP

	accounts := account.NewService(
		db,
		clock.System{},
		notify.OtpOverSMS{Channel: channel},
		cfg.OtpPepper,
		limits,
		cfg.EchoOtpCode,
	)
	objectStore, err := media.OpenStore(ctx, media.StoreConfig{
		Provider: cfg.MediaStorage, LocalRoot: cfg.MediaLocalRoot, PublicBaseURL: cfg.MediaPublicBaseURL,
		Bucket: cfg.MediaBucket, Prefix: cfg.MediaPrefix, Region: cfg.MediaRegion,
		Endpoint: cfg.MediaEndpoint, PathStyle: cfg.MediaPathStyle,
	})
	if err != nil {
		return err
	}
	defer func() { _ = objectStore.Close() }()
	mediaService := media.NewService(db, objectStore)
	listingService := listing.NewService(db, objectStore)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(accounts, listingService, mediaService, log, cfg).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Info("api listening",
		slog.String("addr", cfg.Addr),
		slog.String("env", string(cfg.Environment)),
		slog.String("notify", channel.Name()))

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
