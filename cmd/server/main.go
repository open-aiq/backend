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

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go-aiq-backend/docs"
	"go-aiq-backend/internal/account"
	"go-aiq-backend/internal/admin"
	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/devicereading"
	"go-aiq-backend/internal/firmware"
	"go-aiq-backend/internal/platform/config"
	"go-aiq-backend/internal/platform/database"
	"go-aiq-backend/internal/platform/middleware"
	"go-aiq-backend/internal/platform/problem"
	"go-aiq-backend/internal/push"
	"go-aiq-backend/internal/server"
	versionapi "go-aiq-backend/internal/version"
)

// version is the build version, injected from the VERSION file at build time
// via -ldflags "-X main.version=<tag>" (Makefile, Dockerfile, release.sh).
// Defaults to "dev" for a plain go build.
var version = "dev"

// HTTP server timeouts. Every route answers with a small JSON body and request
// bodies are capped at 64 KiB, so nothing streams and whole-request deadlines
// are safe. They stop slow or stalled clients from holding connections open.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 120 * time.Second
)

// Budget per client IP across the unauthenticated /public routes. A map page
// load makes a handful of calls, so this leaves room for people sharing an
// address while stopping scrapers from hammering the database.
const (
	publicRequestsPerWindow = 120
	publicRateWindow        = time.Minute
)

// @title Open AIQ API
// @version 1.0
// @description The Open AIQ backend: devices, their readings and logs, and firmware updates.
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Clerk session token using the Bearer scheme. Example: "Bearer {token}"
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
	clerk.SetKey(cfg.ClerkSecretKey)

	// Connect to Postgres. The server never changes the schema: versioned
	// migrations are applied by the container entrypoint before it starts
	// (scripts/docker-entrypoint.sh), or locally with `make migration:apply`.
	client, err := database.New(cfg)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer client.Close()

	// Wire up the air quality domain (aggregated reads over device readings).
	airQualityService := airquality.NewService(airquality.NewEntRepository(client))
	airQualityHandler := airquality.NewHandler(airQualityService)

	// Wire up firmware releases and owner-approved OTA updates. The firmware
	// service also supplies the "ota" badge state in device listings.
	firmwareService := firmware.NewService(firmware.NewEntRepository(client))
	firmwareHandler := firmware.NewHandler(firmwareService)

	// Wire up the device domain. Its service also authenticates the requests
	// physical devices make, through one shared middleware.
	deviceService := device.NewService(device.NewEntRepository(client), firmwareService)
	deviceHandler := device.NewHandler(deviceService)
	deviceAuth := middleware.DeviceAuth(deviceService)

	// Wire up the device reading domain (data ingestion).
	readingHandler := devicereading.NewHandler(devicereading.NewService(devicereading.NewEntRepository(client)))

	// Wire up the location log: where each device is and has been.
	locationService := devicelocation.NewService(devicelocation.NewEntRepository(client))
	locationHandler := devicelocation.NewHandler(locationService)

	// Wire up account deletion: it removes the user's devices (their readings,
	// logs and OTA jobs cascade), then the Clerk user.
	accountService := account.NewService(account.NewEntRepository(client), account.ClerkUsers{})
	accountHandler := account.NewHandler(accountService)

	// Wire up push notifications. Without Firebase credentials the server
	// still stores tokens, but sends nothing.
	var pushSender push.Sender
	if cfg.FirebaseServiceAccount == "" {
		logger.Warn("push notifications are off: FIREBASE_SERVICE_ACCOUNT is not set")
	} else if pushSender, err = push.NewFCM(cfg.FirebaseServiceAccount); err != nil {
		logger.Error("failed to set up push notifications", "error", err)
		os.Exit(1)
	}
	pushService := push.NewService(push.NewEntRepository(client), pushSender)

	// Wire up device log ingestion and its retention job.
	logService := devicelog.NewService(devicelog.NewEntRepository(client))
	logHandler := devicelog.NewHandler(logService)
	retentionCtx, stopRetention := context.WithCancel(context.Background())
	defer stopRetention()
	go logService.RunRetention(retentionCtx, 6*time.Hour, func(err error) {
		logger.Error("device log retention failed", "error", err)
	})

	// Wire up the admin panel. It reuses the domains above, acting as the user
	// an admin is looking at.
	adminService := admin.NewService(admin.NewEntRepository(client), admin.Dependencies{
		Users:     admin.ClerkUsers{},
		Locations: locationService,
		Devices:   deviceService,
		Readings:  airQualityService,
		Logs:      logService,
		Accounts:  accountService,
		Notifier:  pushService,
	})
	if err := adminService.Seed(context.Background(), cfg.AdminSeedEmail); err != nil {
		logger.Error("failed to seed the first admin", "error", err)
		os.Exit(1)
	}

	// Serve Swagger with a relative host so "Try it out" targets whatever
	// origin served the docs (localhost in dev, the real domain in prod, or
	// behind a reverse proxy) instead of the baked-in @host. Leaving Host and
	// Schemes empty makes Swagger UI fall back to the browser's location.
	docs.SwaggerInfo.Host = ""
	docs.SwaggerInfo.Schemes = nil
	// The spec needs a static version; the served one shows the running build.
	docs.SwaggerInfo.Version = version

	// HTTP router.
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	middleware.UseSlogForGinDebug(logger)
	r := gin.New()
	r.HandleMethodNotAllowed = true
	// The client IP comes from Cloudflare's CF-Connecting-IP header, or from
	// X-Forwarded-For only when a listed proxy sent it (see ConfigureClientIP).
	if err := middleware.ConfigureClientIP(r, cfg.TrustedProxies); err != nil {
		logger.Error("invalid trusted proxies", "error", err)
		os.Exit(1)
	}
	r.Use(middleware.RequestLogger(logger), gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Error("panic recovered", "error", recovered)
		if !c.Writer.Written() {
			problem.Write(c, problem.Internal, "The server could not complete the request.")
		}
	}))
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	r.NoRoute(func(c *gin.Context) { problem.Write(c, problem.NotFound, "Route not found.") })
	r.NoMethod(func(c *gin.Context) { problem.Write(c, problem.MethodNotAllowed, "Method not allowed.") })

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Mount the API. The Public guard is one per-IP budget for the /public
	// routes, which need no sign-in. The limiter is in memory: the budget is
	// per server instance and resets on restart. It's keyed by the client IP,
	// which comes from Cloudflare's CF-Connecting-IP header (see
	// middleware.ConfigureClientIP).
	server.RegisterAPI(r, server.Handlers{
		Version:    versionapi.NewHandler(version),
		AirQuality: airQualityHandler,
		Device:     deviceHandler,
		Firmware:   firmwareHandler,
		Logs:       logHandler,
		Locations:  locationHandler,
		Readings:   readingHandler,
		Account:    accountHandler,
		Push:       push.NewHandler(pushService),
		Admin:      admin.NewHandler(adminService),
	}, server.Guards{
		SignedIn: middleware.ClerkAuth(cfg.ClerkAuthorizedParties, cfg.ClerkAllowNativeClients),
		Admin:    middleware.RequireAdmin(adminService),
		Public: middleware.RateLimit(
			middleware.NewRateLimiter(publicRequestsPerWindow, publicRateWindow), middleware.ClientIPKey,
		),
		Device:               deviceAuth,
		FirmwarePublishToken: cfg.FirmwarePublishToken,
	})

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	// Run the server in a goroutine so we can listen for shutdown signals.
	go func() {
		logger.Info("server listening", "address", cfg.Addr(), "environment", cfg.Env, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
