package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"newsletter/api/internal/config"
	"newsletter/api/internal/db"
	"newsletter/api/internal/httpapi"
	"newsletter/api/internal/webui"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var AppVersion = "dev"

func main() {
	cfg := config.Load()
	log.Printf(
		"smtp config detected host_set=%t from_set=%t user_set=%t pass_set=%t xoauth2=%t",
		cfg.SMTPHost != "",
		cfg.SMTPFrom != "",
		cfg.SMTPUser != "",
		cfg.SMTPPass != "",
		cfg.SMTPXoauth2,
	)

	ctx := context.Background()
	mongoClient, err := db.Connect(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatalf("failed to connect to mongodb: %v", err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()

	auth, err := httpapi.NewOIDCAuth(cfg, mongoClient.Database(cfg.MongoDatabase))
	if err != nil {
		log.Fatalf("failed to initialise oidc: %v", err)
	}

	h := httpapi.NewHandler(mongoClient.Database(cfg.MongoDatabase), cfg, strings.TrimSpace(AppVersion))
	if err := h.EnsureArticleTranslations(ctx); err != nil {
		log.Fatalf("failed to ensure article translations: %v", err)
	}
	if err := h.EnsureNewsletterOpenTracking(ctx); err != nil {
		log.Fatalf("failed to ensure newsletter open tracking: %v", err)
	}
	webHandler := webui.Handler()
	go startScheduler(h, cfg.ScheduleTick)

	r := chi.NewRouter()
	// Drop token query params before the request logger runs. MCP authenticates
	// only from the Authorization header.
	r.Use(httpapi.StripCredentialQuery)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	// Limit request body size to 10 MB to prevent memory exhaustion attacks.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// OIDC callback at top level (registered with identity provider as /callback)
	r.Get("/callback", auth.HandleCallback)
	r.Get("/view/{slug}", func(w http.ResponseWriter, r *http.Request) {
		h.GetPublicNewsletterBySlug(w, r, chi.URLParam(r, "slug"))
	})
	r.Get("/t/{token}.gif", func(w http.ResponseWriter, r *http.Request) {
		h.TrackNewsletterOpen(w, r, chi.URLParam(r, "token"))
	})

	// MCP sits outside the session-cookie group. Callers authenticate with an
	// API token. The handler is stateless JSON, so this route does not hold
	// the 30s request timeout open with an event stream.
	mcpEndpoint := h.MCPEndpoint(auth)
	r.Handle("/mcp", mcpEndpoint)
	r.Handle("/mcp/", mcpEndpoint)

	httpapi.MountAPI(r, h, auth)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		webHandler.ServeHTTP(w, r)
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		webHandler.ServeHTTP(w, r)
	})

	addr := ":" + cfg.Port
	log.Printf("api server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func startScheduler(h *httpapi.Handler, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := h.RunSchedulerOnce(ctx); err != nil {
			log.Printf("scheduler loop error: %v", err)
		}
		cancel()
	}
}
