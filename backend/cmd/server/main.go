package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/api"
	"github.com/szaher/designs/aiexphub/backend/internal/api/handlers"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
	"github.com/szaher/designs/aiexphub/backend/internal/store/postgres"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			runMigrations()
			return
		case "serve":
			runServer()
			return
		default:
			log.Fatalf("Unknown command: %s. Use 'migrate' or 'serve'.", os.Args[1])
		}
	}
	runServer()
}

func runMigrations() {
	dbURL := mustEnv("DATABASE_URL")
	migrationsPath := os.Getenv("MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "file://internal/store/migrations"
	}
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrator: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migrations applied successfully.")
}

func runServer() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	devMode := os.Getenv("DEV_MODE") == "true"

	// Database connection
	dbURL := mustEnv("DATABASE_URL")
	poolCfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("Failed to parse database URL: %v", err)
	}
	poolCfg.MaxConns = 20

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	log.Println("Connected to database.")

	// Stores
	experimentStore := postgres.NewExperimentStore(pool)
	hypothesisStore := postgres.NewHypothesisStore(pool)
	metricStore := postgres.NewMetricStore(pool)
	spendStore := postgres.NewSpendStore(pool)
	artifactStore := postgres.NewArtifactStore(pool)
	decisionStore := postgres.NewDecisionStore(pool)
	scoreStore := postgres.NewScoreStore(pool)
	scoreWeightStore := postgres.NewScoreWeightStore(pool)
	historyStore := postgres.NewHistoryStore(pool)
	webhookMappingStore := postgres.NewWebhookMappingStore(pool)

	// Services
	historySvc := service.NewHistoryService(historyStore)
	experimentSvc := service.NewExperimentService(experimentStore, hypothesisStore, metricStore, historySvc)
	duplicateSvc := service.NewDuplicateService(experimentStore, 0.3)
	scoringSvc := service.NewScoringService(scoreStore, scoreWeightStore)
	portfolioSvc := service.NewPortfolioService(
		experimentStore, hypothesisStore, metricStore,
		spendStore, decisionStore, artifactStore, scoreStore,
	)
	webhookSvc := service.NewWebhookService(webhookMappingStore, experimentStore, historySvc)

	// Auth middleware
	var authProvider api.AuthProvider
	if devMode {
		log.Println("WARNING: Running in DEV_MODE - authentication is bypassed, all requests are admin")
		authProvider = middleware.NewDevAuthMiddleware()
	} else {
		authMW, err := middleware.NewAuthMiddleware(ctx, middleware.AuthConfig{
			OIDCIssuerURL: mustEnv("OIDC_ISSUER_URL"),
			ClientID:      mustEnv("OIDC_CLIENT_ID"),
			ClientSecret:  mustEnv("OIDC_CLIENT_SECRET"),
			SessionSecret: mustEnv("SESSION_SECRET"),
		}, nil)
		if err != nil {
			log.Fatalf("Failed to initialize auth middleware: %v", err)
		}
		authProvider = authMW
	}

	// Rate limiter
	rl := middleware.NewRateLimiter(100, 200)

	// CORS origins
	allowOrigins := []string{"http://localhost:5173"}
	if env := os.Getenv("CORS_ORIGINS"); env != "" {
		allowOrigins = strings.Split(env, ",")
	}

	// Static file serving
	staticDir := os.Getenv("STATIC_DIR")

	// Webhook secrets
	githubSecret := os.Getenv("GITHUB_WEBHOOK_SECRET")
	jiraSecret := os.Getenv("JIRA_WEBHOOK_SECRET")

	// Handlers
	experimentHandler := handlers.NewExperimentHandler(
		experimentSvc, duplicateSvc,
		hypothesisStore, metricStore, spendStore, artifactStore, decisionStore, scoringSvc, historySvc,
	)
	subResourceHandler := handlers.NewSubResourceHandler(
		metricStore, spendStore, artifactStore, decisionStore, scoringSvc, historySvc,
	)
	portfolioHandler := handlers.NewPortfolioHandler(portfolioSvc)
	adminHandler := handlers.NewAdminHandler(nil, scoringSvc)
	webhookHandler := handlers.NewWebhookHandler(webhookSvc, githubSecret, jiraSecret)

	// Router
	router := api.NewRouter(api.RouterConfig{
		Auth:         authProvider,
		AllowOrigins: allowOrigins,
		RateLimiter:  rl,
		StaticDir:    staticDir,
		Experiments:  experimentHandler,
		SubResource:  subResourceHandler,
		Portfolio:    portfolioHandler,
		Admin:        adminHandler,
		Webhooks:     webhookHandler,
	})

	// Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server starting on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-sigCh
	log.Println("Shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}
	log.Println("Server stopped.")
}

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("Required environment variable %s is not set", key)
	}
	return val
}
