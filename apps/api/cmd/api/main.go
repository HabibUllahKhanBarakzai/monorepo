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
	"github.com/prelovedpk/preloved/apps/api/internal/listingintake"
	"github.com/prelovedpk/preloved/apps/api/internal/marketplacesearch"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/moderation"
	"github.com/prelovedpk/preloved/apps/api/internal/negotiation"
	"github.com/prelovedpk/preloved/apps/api/internal/notification"
	"github.com/prelovedpk/preloved/apps/api/internal/notify"
	"github.com/prelovedpk/preloved/apps/api/internal/order"
	"github.com/prelovedpk/preloved/apps/api/internal/paymenttracking"
	"github.com/prelovedpk/preloved/apps/api/internal/payoutdestination"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/review"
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
	broker, err := notification.OpenRedisBroker(ctx, cfg.RedisURL, log)
	if err != nil {
		return err
	}
	defer func() { _ = broker.Close() }()
	notificationService := notification.NewService(db, broker)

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
	moderationService := moderation.NewService(db, listingService, objectStore)
	extractor := listingintake.NewOpenAIExtractor(listingintake.OpenAIConfig{
		BaseURL: cfg.AIBaseURL, APIKey: cfg.AIAPIKey, Model: cfg.AIModel,
		MaxConcurrency: cfg.AIMaxConcurrency, DisableThinking: cfg.AIProvider == "dashscope",
	})
	intakeService := listingintake.NewService(db, objectStore, extractor, clock.System{}, cfg.AITimeout)
	searchInterpreter := marketplacesearch.NewOpenAIInterpreter(marketplacesearch.OpenAIConfig{
		BaseURL: cfg.AIBaseURL, APIKey: cfg.AIAPIKey, Model: cfg.AIModel,
		MaxConcurrency: cfg.AIMaxConcurrency, DisableThinking: cfg.AIProvider == "dashscope",
	})
	searchService := marketplacesearch.NewService(listingService, searchInterpreter, cfg.AITimeout)
	var paymentProvider order.PaymentProvider = order.UnconfiguredProvider{}
	if cfg.Environment == config.Development {
		paymentProvider = order.NewDemoProvider(cfg.WebOrigin)
	}
	orderService := order.NewService(db, clock.System{}, paymentProvider, notificationService)
	paymentTrackingService := paymenttracking.NewService(db, clock.System{}, notificationService)
	reviewService := review.NewService(db, clock.System{}, notificationService)
	negotiationService := negotiation.NewService(db, clock.System{}, notificationService)
	payoutDestinations := payoutdestination.NewService(db)
	go expireAbandonedCheckouts(ctx, orderService, log)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(accounts, listingService, intakeService, searchService, mediaService, moderationService, negotiationService, notificationService, orderService, paymentTrackingService, reviewService, payoutDestinations, log, cfg).Routes(),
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
		slog.String("notify", channel.Name()),
		slog.String("ai_provider", cfg.AIProvider),
		slog.String("ai_model", cfg.AIModel))

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func expireAbandonedCheckouts(ctx context.Context, orders *order.Service, log *slog.Logger) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := orders.ExpireStale(ctx, 100); err != nil && ctx.Err() == nil {
			log.Error("expire abandoned checkouts", slog.Any("error", err))
		}
		if err := orders.CompleteInspectionWindows(ctx, 100); err != nil && ctx.Err() == nil {
			log.Error("complete inspection windows", slog.Any("error", err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
