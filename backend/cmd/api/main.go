package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/agentops"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant"
	assistantconfig "github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cartrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/repository"
	cartservice "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/service"
	cataloguerepo "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/repository"
	catalogueservice "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	customerrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/repository"
	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	discoveryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/repository"
	discoveryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/dispatch"
	httpxhandlers "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/handlers"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/router"
	identityrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	inventoryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/repository"
	inventoryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/logging"
	onboardingrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/repository"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	ordersrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/repository"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
	paymentsrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/repository"
	paymentsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/reports"
	reviewsrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/repository"
	reviewsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/routing"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
	udhaaronline "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/online"
	udhaarrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/repository"
	udhaarservice "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/weather"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Do not log secret values; config errors are safe.
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("config_error", "error", err.Error())
		os.Exit(1)
	}
	logger := logging.New(cfg.LogLevel)

	db, err := postgres.OpenWithSettings(cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBConnMaxLifetime)
	if err != nil {
		logger.Error("db_connect_error", "error", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	repo := identityrepo.NewPostgres(db)
	tokens := service.NewTokenManager(cfg.JWTSigningSecret, cfg.SessionTTL)
	svc := service.New(repo, tokens, audit.Logger{DB: db}, cfg.RefreshTTL)

	var store onboardingstorage.ObjectStore = onboardingstorage.Disabled{}
	if cfg.AgentStorageEnabled() {
		store = onboardingstorage.NewSupabase(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseAgentBucket)
	}
	onboardingSvc := onboardingservice.New(onboardingrepo.NewPostgres(db), store, audit.Logger{DB: db})

	var productStore catalogueservice.ObjectStore = onboardingstorage.Disabled{}
	if cfg.ProductStorageEnabled() {
		productStore = onboardingstorage.NewSupabase(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseProductBucket)
	}
	imageURLs := storageurls.New(cfg.SupabaseURL, cfg.SupabaseProductBucket)
	catalogueRepo := cataloguerepo.NewPostgres(db).WithImageURLResolver(imageURLs.PublicProductImageURL)
	catalogueSvc := catalogueservice.New(catalogueRepo, productStore, audit.Logger{DB: db})

	customerRepo := customerrepo.NewPostgresRepository(db)
	customerSvc := customerservice.New(customerRepo, audit.Logger{DB: db})

	var roadRouter *routing.Client
	if cfg.OSRMBaseURL != "" {
		roadRouter = &routing.Client{BaseURL: cfg.OSRMBaseURL, Profile: cfg.OSRMProfile, Timeout: cfg.OSRMRequestTimeout, MaxRetries: cfg.OSRMMaxRetries}
	}
	discoveryRepo := discoveryrepo.NewPostgresRepository(db).WithImageURLResolver(imageURLs.PublicProductImageURL).WithRouting(roadRouter)
	discoverySvc := discoveryservice.New(discoveryRepo, audit.Logger{DB: db})

	cartRepo := cartrepo.NewPostgresRepository(db).WithRouting(roadRouter)
	cartSvc := cartservice.New(cartRepo, audit.Logger{DB: db})

	inventorySvc := inventoryservice.New(inventoryrepo.NewPostgres(db), audit.Logger{DB: db})
	udhaarSvc := udhaarservice.New(udhaarrepo.NewPostgresRepository(db), audit.Logger{DB: db})
	ordersRepo := ordersrepo.NewPostgresRepository(db)
	ordersSvc := ordersservice.New(ordersRepo, cartSvc, customerSvc, onboardingSvc, inventorySvc, udhaarSvc, audit.Logger{DB: db})
	paymentsSvc := paymentsservice.New(paymentsrepo.NewPostgresRepository(db), ordersRepo, ordersSvc, &cfg, audit.Logger{DB: db})
	udhaarOnlineSvc := &udhaaronline.Service{DB: db, Config: &cfg}
	agentOpsSvc := &agentops.Service{DB: db, Audit: audit.Logger{DB: db}}
	dispatchSvc := &dispatch.Service{DB: db, Audit: audit.Logger{DB: db}}
	reviewsSvc := reviewsservice.New(reviewsrepo.NewPostgres(db), audit.Logger{DB: db})

	assistantCfg, err := assistantconfig.Load()
	if err != nil {
		logger.Error("assistant_config_error", "error", err.Error())
		os.Exit(1)
	}

	assistantSvc, err := assistant.NewAssistantService(db, assistantCfg, svc, catalogueSvc, audit.Logger{DB: db})
	if err != nil {
		logger.Error("assistant_init_error", "error", err.Error())
		os.Exit(1)
	}

	rate := service.NewRateLimiter(20, time.Minute)
	h := router.New(router.Deps{
		Auth:            &httpxhandlers.AuthHandler{Svc: svc, AppEnv: cfg.AppEnv, RefreshTTL: cfg.RefreshTTL},
		Admin:           &httpxhandlers.AdminHandler{Svc: svc, DB: db, ProductImageResolver: imageURLs},
		Onboarding:      &httpxhandlers.OnboardingHandler{Svc: onboardingSvc},
		VendorOps:       &httpxhandlers.VendorOperationsHandler{Svc: onboardingSvc},
		Catalogue:       &httpxhandlers.CatalogueHandler{Svc: catalogueSvc},
		AdminOnboarding: &httpxhandlers.AdminOnboardingHandler{Svc: onboardingSvc},
		Customer:        &httpxhandlers.CustomerHandler{CustomerSvc: customerSvc, DiscoverySvc: discoverySvc, CartSvc: cartSvc},
		Orders:          &httpxhandlers.OrderHandler{Svc: ordersSvc},
		Payments:        &httpxhandlers.PaymentHandler{Svc: paymentsSvc, OrderSvc: ordersSvc, UdhaarOnline: udhaarOnlineSvc},
		Udhaar:          &httpxhandlers.UdhaarHandler{Svc: udhaarSvc, Onboarding: onboardingSvc},
		Reviews:         &httpxhandlers.ReviewHandler{Svc: reviewsSvc, Onboarding: onboardingSvc},
		Reports:         &httpxhandlers.ReportHandler{Service: &reports.Service{DB: db}, Onboarding: onboardingSvc},
		Weather:         &httpxhandlers.WeatherHandler{Client: &weather.Client{Key: cfg.OpenWeatherAPIKey, BaseURL: cfg.OpenWeatherBaseURL, TTL: cfg.OpenWeatherCacheTTL}, Onboarding: onboardingSvc, Customer: customerSvc},
		UdhaarOnline:    &httpxhandlers.UdhaarOnlineHandler{Svc: udhaarOnlineSvc},
		AgentOps:        &httpxhandlers.AgentOpsHandler{Svc: agentOpsSvc},
		Dispatch:        &httpxhandlers.DispatchHandler{Svc: dispatchSvc},
		Assistant:       &httpxhandlers.AssistantHandler{Svc: assistantSvc, Onboarding: onboardingSvc},
		Health:          &httpxhandlers.HealthHandler{DB: db},
		AuthMW:          middleware.AuthDeps{Tokens: tokens, Users: repo},
		RateLimit:       func(key string) bool { return rate.Allow(key, time.Now()) },
	})

	var handler http.Handler = h
	handler = middleware.BodyLimitFunc(func(r *http.Request) int64 {
		if r.URL.Path == "/api/v1/agent/application/licence-upload" ||
			r.URL.Path == "/api/v1/vendor/products/image-upload" {
			return (5 << 20) + (1 << 20) // 5 MiB file plus multipart overhead
		}
		return 1 << 20
	}, handler)
	handler = middleware.CORS(cfg.CORSAllowedOrigins, handler)
	handler = middleware.Logging(logger, handler)
	handler = middleware.RequestID(handler)
	handler = middleware.Recover(logger, handler)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}

	sweepCtx, sweepCancel := context.WithCancel(context.Background())
	defer sweepCancel()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-sweepCtx.Done():
				return
			case <-ticker.C:
				if n, err := dispatchSvc.Expire(sweepCtx); err != nil {
					logger.Error("delivery_request_expiry_error", "error", err.Error())
				} else if n > 0 {
					logger.Info("delivery_requests_expired", "count", n)
				}
				if n, err := ordersSvc.ExpireUnansweredOrders(sweepCtx); err != nil {
					logger.Error("order_timeout_sweep_error", "error", err.Error())
				} else if n > 0 {
					logger.Info("orders_timed_out", "count", n)
				}
				if n, err := ordersSvc.ExpireUnpaidOrders(sweepCtx); err != nil {
					logger.Error("payment_timeout_sweep_error", "error", err.Error())
				} else if n > 0 {
					logger.Info("orders_payment_expired", "count", n)
				}
			}
		}
	}()

	go func() {
		logger.Info("server_starting", "port", cfg.Port, "app_env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server_error", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	sweepCancel()
	_ = srv.Shutdown(ctx)
	logger.Info("server_stopped")
}
