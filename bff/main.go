// Command bff is the backend-for-frontend of swim-gen.
//
// It terminates browser traffic for the SPA, applies CORS, security headers,
// request logging and rate limiting, and forwards everything below /api to the Go
// backend with both the caller's Supabase token and a Google Identity token.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/5pirit5eal/swim-gen/bff/internal/auth"
	"github.com/5pirit5eal/swim-gen/bff/internal/config"
	"github.com/5pirit5eal/swim-gen/bff/internal/cors"
	"github.com/5pirit5eal/swim-gen/bff/internal/logging"
	"github.com/5pirit5eal/swim-gen/bff/internal/proxy"
	"github.com/5pirit5eal/swim-gen/bff/internal/ratelimit"
	"github.com/5pirit5eal/swim-gen/bff/internal/security"
	"github.com/5pirit5eal/swim-gen/bff/internal/telemetry"
)

func main() {
	envFile := flag.String("env", ".env", "path to .env file")
	flag.Parse()

	if err := config.LoadEnvFile(*envFile); err != nil {
		log.Fatalf("loading %s: %v", *envFile, err)
	}

	cfg := config.Load()
	logger := logging.New(os.Stdout, logging.ParseLevel(cfg.LogLevel), onCloudRun())
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := telemetry.Init(ctx, telemetry.Options{
		ServiceName: cfg.ServiceName,
		ProjectID:   cfg.GoogleCloudProject,
		SamplerArg:  cfg.SamplerArg,
	})
	if err != nil {
		logger.Warn("Failed to initialize tracing, continuing without it", "error", err)
	} else {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				logger.Warn("Failed to shut down the tracer", "error", err)
			}
		}()
	}

	handler, err := newHandler(handlerOptions{config: cfg, logger: logger})
	if err != nil {
		logger.Error("Invalid configuration", "error", err)
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No write timeout: plan generation legitimately takes minutes.
	}

	go func() {
		logger.Info("BFF server listening", "port", cfg.Port, "logLevel", cfg.LogLevel)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server stopped with error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Warn("Failed to shut down the server gracefully", "error", err)
	}
}

// handlerOptions are the collaborators of the HTTP handler chain.
type handlerOptions struct {
	config      config.Config
	logger      *slog.Logger
	backendAuth proxy.BackendAuth
	limiter     *ratelimit.Limiter
	client      *http.Client
}

// newHandler assembles the middleware chain:
// tracing, request logging, security headers, CORS, and for /api rate limiting
// in front of the backend proxy.
func newHandler(options handlerOptions) (http.Handler, error) {
	cfg := options.config
	logger := options.logger
	if logger == nil {
		logger = slog.Default()
	}

	target, err := url.Parse(cfg.BackendURL)
	if err != nil || target.Host == "" {
		return nil, errors.New("BACKEND_URL must be an absolute URL, got " + cfg.BackendURL)
	}

	backendAuth := options.backendAuth
	if backendAuth == nil {
		backendAuth = &auth.HeaderBuilder{
			BackendURL:  cfg.BackendURL,
			Environment: cfg.Environment,
			Fetcher:     &auth.GoogleTokenFetcher{},
			Logger:      logger,
		}
	}

	limiter := options.limiter
	if limiter == nil {
		limiter = ratelimit.New(ratelimit.Limit, ratelimit.Window)
	}

	client := options.client
	if client == nil {
		// The instrumented transport propagates the trace context to the backend.
		client = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
	}

	api := ratelimit.Middleware(limiter, rateLimitKey, &proxy.Handler{
		Target: target,
		Client: client,
		Auth:   backendAuth,
		Logger: logger,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("OK"))
	})
	mux.Handle("/api", api)
	mux.Handle("/api/", api)

	var handler http.Handler = mux
	handler = cors.Middleware(cors.Options{AllowedOrigins: cors.ParseOrigins(cfg.FrontendURL)}, handler)
	handler = security.Headers(handler)
	handler = logging.RequestLogger(logger, cfg.GoogleCloudProject, handler)

	return otelhttp.NewHandler(handler, cfg.ServiceName, otelhttp.WithSpanNameFormatter(spanName)), nil
}

// rateLimitKey identifies the caller: the authenticated user when a bearer token
// is present, otherwise the client IP.
func rateLimitKey(r *http.Request) string {
	if subject := auth.SubjectFromRequest(r); subject != "" {
		return "user:" + subject
	}
	return "ip:" + security.ClientIP(r)
}

func spanName(_ string, r *http.Request) string {
	return r.Method + " " + r.URL.Path
}

func onCloudRun() bool {
	_, exists := os.LookupEnv("K_SERVICE")
	return exists
}
