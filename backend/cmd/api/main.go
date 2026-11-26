//go:build !coverage

package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dioeng/ecommerce-challenge/cmd/api/route"
	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/environment/config"
	"github.com/dioeng/ecommerce-challenge/internal/handler"
	"github.com/dioeng/ecommerce-challenge/internal/payment"
	portsservice "github.com/dioeng/ecommerce-challenge/internal/ports/service"
	"github.com/dioeng/ecommerce-challenge/internal/repository"
	"github.com/dioeng/ecommerce-challenge/internal/service"
	"github.com/dioeng/ecommerce-challenge/internal/worker"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error(commons.LogEventConfigError, commons.LogAttrError, err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mongoDB, err := repository.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		log.Error(commons.LogEventDBConnectFailed, commons.LogAttrError, err)
		os.Exit(1)
	}
	defer func() { _ = mongoDB.Close(context.Background()) }()

	productRepo := repository.NewProductRepo(mongoDB.Database)
	orderRepo := repository.NewOrderRepo(mongoDB)
	userRepo := repository.NewUserRepo(mongoDB.Database)
	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.TokenTTL)
	tokens.UseFirebase(cfg.FirebaseProjectID)

	productSvc := service.NewProductService(productRepo, log)
	authSvc := service.NewAuthService(userRepo, tokens, log)
	var payProvider portsservice.Payment = payment.FakeProvider{FrontendBaseURL: cfg.FrontendBaseURL}
	if cfg.PaymentProvider == string(domain.PaymentProviderStripe) {
		payProvider = payment.NewStripeProvider(cfg.StripeSecretKey, cfg.FrontendBaseURL)
	}
	notifier := worker.LogNotifier{Log: log}
	checkoutSvc := service.NewCheckoutService(productRepo, orderRepo, payProvider, notifier, cfg.ReservationTTL, log)

	expiry := worker.ExpiryWorker{Orders: orderRepo, Log: log, Workers: 8}
	expiry.Start(ctx, time.Minute)

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: route.New(route.Dependencies{
			Log:      log,
			Origin:   cfg.FrontendBaseURL,
			Tokens:   tokens,
			Auth:     handler.NewAuthHandler(authSvc),
			Products: handler.NewProductHandler(productSvc),
			Checkout: handler.NewCheckoutHandler(checkoutSvc, string(payProvider.Name())),
			Health:   handler.NewHealthHandler(mongoDB.Client),
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info(commons.LogEventAPIListening,
			commons.LogAttrAddr, cfg.HTTPAddr,
			commons.LogAttrEnv, cfg.Env,
			commons.LogAttrConfig, cfg.SourcePath,
			commons.LogAttrPayment, payProvider.Name(),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error(commons.LogEventServerFailed, commons.LogAttrError, err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
