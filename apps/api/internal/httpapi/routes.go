package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// MountAPI registers the /api route tree.
// Article and newsletter reads accept a session cookie or an API token.
// Token visibility matches MCP: the caller's articles, public or unclaimed
// articles, the caller's newsletters, and unclaimed newsletters.
// Every other route requires a session cookie.
func MountAPI(r chi.Router, h *Handler, auth *OIDCAuth) {
	r.Route("/api", func(api chi.Router) {
		api.Get("/auth/login", auth.HandleLogin)
		api.Post("/auth/logout", auth.HandleLogout)
		api.Get("/auth/me", auth.HandleMe)
		api.Get("/runtime-config", h.GetRuntimeConfig)

		api.Route("/articles", func(article chi.Router) {
			article.With(auth.ContentReadMiddleware).Get("/", h.ListArticles)
			article.With(auth.ContentReadMiddleware).Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
				h.GetArticle(w, r, chi.URLParam(r, "id"))
			})
			article.Group(func(writes chi.Router) {
				writes.Use(auth.Middleware)
				writes.Post("/", h.CreateArticle)
				writes.Post("/{id}/claim", func(w http.ResponseWriter, r *http.Request) {
					h.ClaimArticle(w, r, chi.URLParam(r, "id"))
				})
				writes.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.UpdateArticle(w, r, chi.URLParam(r, "id"))
				})
				writes.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.DeleteArticle(w, r, chi.URLParam(r, "id"))
				})
			})
		})

		api.Route("/newsletters", func(newsletter chi.Router) {
			newsletter.With(auth.ContentReadMiddleware).Get("/", h.ListNewsletters)
			newsletter.With(auth.ContentReadMiddleware).Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
				h.GetNewsletter(w, r, chi.URLParam(r, "id"))
			})
			newsletter.Group(func(writes chi.Router) {
				writes.Use(auth.Middleware)
				writes.Post("/", h.CreateNewsletter)
				writes.Get("/templates", h.ListNewsletterTemplates)
				writes.Post("/{id}/claim", func(w http.ResponseWriter, r *http.Request) {
					h.ClaimNewsletter(w, r, chi.URLParam(r, "id"))
				})
				writes.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.UpdateNewsletter(w, r, chi.URLParam(r, "id"))
				})
				writes.Get("/{id}/preview", func(w http.ResponseWriter, r *http.Request) {
					h.GetNewsletterPreview(w, r, chi.URLParam(r, "id"))
				})
				writes.Post("/{id}/favorite", func(w http.ResponseWriter, r *http.Request) {
					h.SetNewsletterFavorite(w, r, chi.URLParam(r, "id"))
				})
				writes.Post("/{id}/send-now", func(w http.ResponseWriter, r *http.Request) {
					h.SendNewsletterNow(w, r, chi.URLParam(r, "id"))
				})
				writes.Post("/{id}/schedule", func(w http.ResponseWriter, r *http.Request) {
					h.ScheduleNewsletter(w, r, chi.URLParam(r, "id"))
				})
				writes.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.DeleteNewsletter(w, r, chi.URLParam(r, "id"))
				})
			})
		})

		api.Group(func(protected chi.Router) {
			protected.Use(auth.Middleware)
			mountAPITokenRoutes(protected, auth)

			protected.Route("/headers", func(header chi.Router) {
				header.Post("/", h.CreateHeader)
				header.Get("/", h.ListHeaders)
				header.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.UpdateHeader(w, r, chi.URLParam(r, "id"))
				})
				header.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.DeleteHeader(w, r, chi.URLParam(r, "id"))
				})
			})

			protected.Get("/saved-icons", h.GetSavedIcons)
			protected.Put("/saved-icons", h.PutSavedIcons)

			protected.Route("/contacts", func(contact chi.Router) {
				contact.Post("/", h.CreateContact)
				contact.Get("/", h.ListContacts)
				contact.Post("/import", h.BulkImportContacts)
				contact.Put("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.UpdateContact(w, r, chi.URLParam(r, "id"))
				})
				contact.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
					h.DeleteContact(w, r, chi.URLParam(r, "id"))
				})
			})

			protected.Get("/report", h.GetReport)
			protected.Post("/render/markdown", h.RenderMarkdown)
		})
	})
}

func mountAPITokenRoutes(protected chi.Router, auth *OIDCAuth) {
	for _, prefix := range []string{"/api-tokens", "/mcp-tokens"} {
		protected.Post(prefix, auth.CreateMCPToken)
		protected.Get(prefix, auth.ListMCPTokens)
		protected.Delete(prefix+"/{id}", func(w http.ResponseWriter, r *http.Request) {
			auth.RevokeMCPToken(w, r, chi.URLParam(r, "id"))
		})
	}
}
