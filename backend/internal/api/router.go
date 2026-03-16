package api

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/api/handlers"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
)

// AuthProvider is implemented by both AuthMiddleware and DevAuthMiddleware.
type AuthProvider interface {
	Middleware() func(http.Handler) http.Handler
	HandleCallback(http.ResponseWriter, *http.Request)
	HandleLogin(http.ResponseWriter, *http.Request)
	HandleMe(http.ResponseWriter, *http.Request)
	HandleLogout(http.ResponseWriter, *http.Request)
}

type RouterConfig struct {
	Auth         AuthProvider
	AllowOrigins []string
	RateLimiter  *middleware.RateLimiter
	StaticDir    string // serve frontend SPA from this dir if set

	Experiments   *handlers.ExperimentHandler
	SubResource   *handlers.SubResourceHandler
	Portfolio     *handlers.PortfolioHandler
	Admin         *handlers.AdminHandler
	Webhooks      *handlers.WebhookHandler
	Comments      *handlers.CommentHandler
	Notifications *handlers.NotificationHandler
	MVP           *handlers.MVPHandler
	Business      *handlers.BusinessHandler
	Ideas         *handlers.IdeaHandler
	Timeline      *handlers.TimelineHandler
}

func NewRouter(cfg RouterConfig) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(corsMiddleware(cfg.AllowOrigins))
	if cfg.RateLimiter != nil {
		r.Use(cfg.RateLimiter.Middleware())
	}

	// Health check (unauthenticated)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Auth routes (unauthenticated)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Get("/callback", cfg.Auth.HandleCallback)
		r.Get("/login", cfg.Auth.HandleLogin)
	})

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(cfg.Auth.Middleware())

		// Auth info
		r.Get("/api/v1/auth/me", cfg.Auth.HandleMe)
		r.Post("/api/v1/auth/logout", cfg.Auth.HandleLogout)

		// Experiments
		r.Route("/api/v1/experiments", func(r chi.Router) {
			r.With(middleware.RequireViewer()).Get("/", cfg.Experiments.List)
			r.With(middleware.RequireEditor()).Post("/", cfg.Experiments.Create)

			r.Route("/{experimentID}", func(r chi.Router) {
				r.With(middleware.RequireViewer()).Get("/", cfg.Experiments.Get)
				r.With(middleware.RequireEditor()).Patch("/", cfg.Experiments.Update)
				r.With(middleware.RequireViewer()).Get("/duplicates", cfg.Experiments.CheckDuplicates)

				// Metrics
				r.With(middleware.RequireEditor()).Post("/metrics", cfg.SubResource.CreateMetric)
				r.With(middleware.RequireEditor()).Patch("/metrics/{metricID}", cfg.SubResource.UpdateMetric)

				// Spend
				r.With(middleware.RequireViewer()).Get("/spend", cfg.SubResource.ListSpend)
				r.With(middleware.RequireEditor()).Post("/spend", cfg.SubResource.CreateSpend)

				// Artifacts
				r.With(middleware.RequireEditor()).Post("/artifacts", cfg.SubResource.CreateArtifact)
				r.With(middleware.RequireEditor()).Delete("/artifacts/{artifactID}", cfg.SubResource.DeleteArtifact)

				// Decisions
				r.With(middleware.RequireViewer()).Get("/decisions", cfg.SubResource.ListDecisions)
				r.With(middleware.RequireEditor()).Post("/decisions", cfg.SubResource.CreateDecision)

				// Score
				r.With(middleware.RequireEditor()).Put("/score", cfg.SubResource.UpsertScore)

				// History
				r.With(middleware.RequireViewer()).Get("/history", cfg.SubResource.ListHistory)

				// Webhook mappings
				r.With(middleware.RequireEditor()).Post("/webhook-mappings", cfg.Webhooks.CreateWebhookMapping)
				r.With(middleware.RequireEditor()).Get("/webhook-mappings", cfg.Webhooks.ListWebhookMappings)
				r.With(middleware.RequireEditor()).Delete("/webhook-mappings/{mappingID}", cfg.Webhooks.DeleteWebhookMapping)

				// Comments
				r.With(middleware.RequireViewer()).Get("/comments", cfg.Comments.ListComments)
				r.With(middleware.RequireViewer()).Post("/comments", cfg.Comments.CreateComment)
				r.With(middleware.RequireViewer()).Delete("/comments/{commentID}", cfg.Comments.DeleteComment)

				// MVP Items
				r.With(middleware.RequireViewer()).Get("/mvp-items", cfg.MVP.ListItems)
				r.With(middleware.RequireEditor()).Post("/mvp-items", cfg.MVP.CreateItem)
				r.With(middleware.RequireEditor()).Patch("/mvp-items/{itemID}", cfg.MVP.UpdateItem)
				r.With(middleware.RequireEditor()).Delete("/mvp-items/{itemID}", cfg.MVP.DeleteItem)

				// Business Analysis
				r.Route("/business", func(r chi.Router) {
					r.With(middleware.RequireViewer()).Get("/market", cfg.Business.GetMarketAnalysis)
					r.With(middleware.RequireEditor()).Put("/market", cfg.Business.UpsertMarketAnalysis)
					r.With(middleware.RequireViewer()).Get("/gtm", cfg.Business.GetGTMStrategy)
					r.With(middleware.RequireEditor()).Put("/gtm", cfg.Business.UpsertGTMStrategy)
					r.With(middleware.RequireViewer()).Get("/roi", cfg.Business.GetROIProjection)
					r.With(middleware.RequireEditor()).Put("/roi", cfg.Business.UpsertROIProjection)
					r.With(middleware.RequireViewer()).Get("/competitive", cfg.Business.ListCompetitiveEntries)
					r.With(middleware.RequireEditor()).Post("/competitive", cfg.Business.CreateCompetitiveEntry)
					r.With(middleware.RequireEditor()).Patch("/competitive/{entryID}", cfg.Business.UpdateCompetitiveEntry)
					r.With(middleware.RequireEditor()).Delete("/competitive/{entryID}", cfg.Business.DeleteCompetitiveEntry)
					r.With(middleware.RequireViewer()).Get("/risks", cfg.Business.ListRiskEntries)
					r.With(middleware.RequireEditor()).Post("/risks", cfg.Business.CreateRiskEntry)
					r.With(middleware.RequireEditor()).Patch("/risks/{entryID}", cfg.Business.UpdateRiskEntry)
					r.With(middleware.RequireEditor()).Delete("/risks/{entryID}", cfg.Business.DeleteRiskEntry)
				})
			})
		})

		// Ideas (Innovation Pipeline)
		r.Route("/api/v1/ideas", func(r chi.Router) {
			r.With(middleware.RequireViewer()).Get("/", cfg.Ideas.ListIdeas)
			r.With(middleware.RequireViewer()).Post("/", cfg.Ideas.CreateIdea)
			r.With(middleware.RequireViewer()).Post("/check-duplicates", cfg.Ideas.CheckDuplicates)
			r.With(middleware.RequireViewer()).Get("/categories", cfg.Ideas.ListCategories)
			r.With(middleware.RequireAdmin()).Post("/categories", cfg.Ideas.CreateCategory)
			r.With(middleware.RequireAdmin()).Patch("/categories/{categoryID}", cfg.Ideas.UpdateCategory)
			r.With(middleware.RequireViewer()).Get("/pipeline-summary", cfg.Ideas.GetPipelineSummary)

			r.Route("/{ideaID}", func(r chi.Router) {
				r.With(middleware.RequireViewer()).Get("/", cfg.Ideas.GetIdea)
				r.With(middleware.RequireViewer()).Patch("/", cfg.Ideas.UpdateIdea)
				r.With(middleware.RequireViewer()).Post("/archive", cfg.Ideas.ArchiveIdea)
				r.With(middleware.RequireViewer()).Post("/vote", cfg.Ideas.ToggleVote)
				r.With(middleware.RequireEditor()).Post("/advance", cfg.Ideas.AdvanceStage)
				r.With(middleware.RequireEditor()).Post("/regress", cfg.Ideas.RegressStage)
				r.With(middleware.RequireAdmin()).Post("/fast-track", cfg.Ideas.FastTrack)

				// Idea Comments
				r.With(middleware.RequireViewer()).Get("/comments", cfg.Ideas.ListIdeaComments)
				r.With(middleware.RequireViewer()).Post("/comments", cfg.Ideas.CreateIdeaComment)
				r.With(middleware.RequireViewer()).Delete("/comments/{commentID}", cfg.Ideas.DeleteIdeaComment)
			})
		})

		// Portfolio
		r.Route("/api/v1/portfolio", func(r chi.Router) {
			r.With(middleware.RequireViewer()).Get("/summary", cfg.Portfolio.Summary)
			r.With(middleware.RequireViewer()).Get("/review-export", cfg.Portfolio.ReviewExport)
		})

		// Timeline
		r.Route("/api/v1/timeline", func(r chi.Router) {
			r.With(middleware.RequireViewer()).Get("/activity", cfg.Timeline.ListActivity)
			r.With(middleware.RequireViewer()).Get("/lifecycle", cfg.Timeline.GetLifecycle)
			r.With(middleware.RequireViewer()).Get("/pipeline", cfg.Timeline.GetPipeline)
		})

		// Notifications
		r.Route("/api/v1/notifications", func(r chi.Router) {
			r.Get("/preferences", cfg.Notifications.GetPreferences)
			r.Put("/preferences", cfg.Notifications.UpdatePreferences)
		})

		// Admin
		r.Route("/api/v1/admin", func(r chi.Router) {
			r.Use(middleware.RequireAdmin())
			r.Get("/users", cfg.Admin.ListUsers)
			r.Put("/users/{subjectID}/role", cfg.Admin.UpdateUserRole)
			r.Put("/users/{subjectID}/active", cfg.Admin.UpdateUserActive)
			r.Get("/score-weights", cfg.Admin.GetScoreWeights)
			r.Put("/score-weights", cfg.Admin.UpdateScoreWeights)
			r.Get("/settings", cfg.Admin.GetSettings)
			r.Put("/settings", cfg.Admin.UpdateSettings)
			r.Get("/notifications/config", cfg.Notifications.GetAdminConfig)
			r.Put("/notifications/config", cfg.Notifications.UpdateAdminConfig)
		})
	})

	// Webhook inbound (HMAC-verified, not session-authenticated)
	r.Post("/api/v1/webhooks/github", cfg.Webhooks.HandleGitHub)
	r.Post("/api/v1/webhooks/jira", cfg.Webhooks.HandleJira)

	// Serve frontend SPA if static dir is configured
	if cfg.StaticDir != "" {
		spaHandler := spaFileServer(cfg.StaticDir)
		r.Get("/*", spaHandler)
	}

	return r
}

// spaFileServer serves static files and falls back to index.html for SPA routing.
func spaFileServer(dir string) http.HandlerFunc {
	fsys := http.Dir(dir)
	fileServer := http.FileServer(fsys)

	return func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Clean(r.URL.Path)
		if path == "/" {
			path = "/index.html"
		}

		// Check if the file exists
		f, err := fsys.Open(strings.TrimPrefix(path, "/"))
		if err != nil {
			if os.IsNotExist(err) || err == fs.ErrNotExist {
				// SPA fallback: serve index.html for client-side routing
				http.ServeFile(w, r, filepath.Join(dir, "index.html"))
				return
			}
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		f.Close()

		fileServer.ServeHTTP(w, r)
	}
}

func corsMiddleware(allowOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			for _, allowed := range allowOrigins {
				if origin == allowed || allowed == "*" {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					break
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
