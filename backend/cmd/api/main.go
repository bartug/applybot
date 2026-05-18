// applybot — HTTP API server
//
// Endpoints (B2):
//   GET    /health
//   GET    /api/v1/ping
//   POST   /api/v1/cv                multipart upload
//   GET    /api/v1/cv                list
//   GET    /api/v1/cv/{id}           get one
//   POST   /api/v1/cv/{id}/parse     trigger Claude parse (sync)
//   DELETE /api/v1/cv/{id}
//   GET    /api/v1/profile           list profiles
//   POST   /api/v1/profile           create
//   GET    /api/v1/profile/{id}
//   PUT    /api/v1/profile/{id}
//   DELETE /api/v1/profile/{id}
//   GET    /api/v1/profile/categories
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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/bartug/applybot/backend/internal/config"
	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/handlers"
	"github.com/bartug/applybot/backend/internal/llm"
	"github.com/bartug/applybot/backend/internal/services/companies"
	"github.com/bartug/applybot/backend/internal/services/cv"
	"github.com/bartug/applybot/backend/internal/services/jobs"
	"github.com/bartug/applybot/backend/internal/services/runs"
)

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel(),
	}))
	slog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// DB
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("postgres connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.MigrateUp(cfg.DatabaseURL); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}

	// LLM (claude CLI)
	llmClient := llm.NewClient(
		llm.WithThrottle(llm.NewThrottle(10, time.Minute)),
		llm.WithTimeout(120*time.Second),
	)
	if err := llmClient.HealthCheck(ctx); err != nil {
		slog.Warn("claude CLI unavailable — parse endpoints will fail", "err", err)
	}

	// Repos
	cvRepo := db.NewCVRepo(pool)
	profileRepo := db.NewProfileRepo(pool)
	runRepo := db.NewRunRepo(pool)
	jobRepo := db.NewJobRepo(pool)
	discRepo := db.NewDiscoveryRunRepo(pool)
	companyRepo := db.NewCompanyRepo(pool)
	outreachRepo := db.NewOutreachRepo(pool)

	// Job source registry
	registry := jobs.NewSourceRegistry()
	registry.Register(jobs.NewRemotive())
	registry.Register(jobs.NewWeWorkRemotely())
	registry.Register(jobs.NewTheMuse())
	registry.Register(jobs.NewAdzuna(cfg.AdzunaAppID, cfg.AdzunaAppKey))

	// Services
	cvService := cv.NewService(cvRepo, llmClient, cfg.CVDir)
	runService := runs.NewService(runRepo, jobRepo, cvRepo, profileRepo, registry)
	companyService := companies.NewService(discRepo, companyRepo, outreachRepo, profileRepo, cvRepo, llmClient)

	// Handlers
	cvH := handlers.NewCVHandler(cvRepo, cvService)
	profH := handlers.NewProfileHandler(profileRepo)
	runH := handlers.NewRunHandler(runRepo, jobRepo, runService, registry)
	companyH := handlers.NewCompanyHandler(discRepo, companyRepo, outreachRepo, companyService)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(300 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", cfg.FrontendOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"applybot-api","version":"0.2.0"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":"pong"}`))
		})
		cvH.Routes(r)
		profH.Routes(r)
		runH.Routes(r)
		companyH.Routes(r)
	})

	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint
		slog.Info("shutdown signal received")
		shctx, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		if err := srv.Shutdown(shctx); err != nil {
			slog.Error("graceful shutdown failed", "err", err)
		}
		close(idleConnsClosed)
	}()

	slog.Info("api server starting", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
	<-idleConnsClosed
	slog.Info("api server stopped")
}
