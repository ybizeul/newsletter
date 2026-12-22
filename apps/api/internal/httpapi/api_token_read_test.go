package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"newsletter/api/internal/model"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestAPITokenReadsSameScopeAsMCP(t *testing.T) {
	auth, handler, endpoint := newMCPIsolation(t)
	router := chi.NewRouter()
	MountAPI(router, handler, auth)

	userA := &User{ID: "subject-a", Email: "A@Example.com", Name: "Ada"}
	userB := &User{ID: "subject-b", Email: "B@Example.com", Name: "Bea"}
	_, tokenA := issueMCPToken(t, auth, userA, "Ada")
	idB, tokenB := issueMCPToken(t, auth, userB, "Bea")

	now := time.Now().UTC()
	insertArticle(t, handler.articles, model.Article{
		ID: "b-private", AuthorID: userB.ID, Owner: "b@example.com", Public: false,
		Title: "B Private Launch", Markdown: "b-only-secret-7f3a", Status: model.ArticleStatusPublished,
		CreatedAt: now, UpdatedAt: now,
	})
	insertArticle(t, handler.articles, model.Article{
		ID: "a-private", AuthorID: userA.ID, Owner: "a@example.com", Public: false,
		Title: "A Private Note", Markdown: "a-only-secret", Status: model.ArticleStatusDraft,
		CreatedAt: now, UpdatedAt: now,
	})
	insertArticle(t, handler.articles, model.Article{
		ID: "public-shared", AuthorID: userB.ID, Owner: "b@example.com", Public: true,
		Title: "Public Brief", Markdown: "everyone-can-read", Status: model.ArticleStatusPublished,
		CreatedAt: now, UpdatedAt: now,
	})
	insertArticle(t, handler.articles, model.Article{
		ID: "unclaimed", AuthorID: "", Owner: "", Public: false,
		Title: "Unclaimed Note", Markdown: "unclaimed-body", Status: model.ArticleStatusDraft,
		CreatedAt: now, UpdatedAt: now,
	})
	insertNewsletter(t, handler.newsletters, model.Newsletter{
		ID: "nl-b", CreatorID: userB.ID, Owner: "b@example.com", Title: "Bea Private Edition",
		IntroMarkdown: "bea-only-intro", Status: model.NewsletterStatusDraft, CreatedAt: now, UpdatedAt: now,
	})
	insertNewsletter(t, handler.newsletters, model.Newsletter{
		ID: "nl-a", CreatorID: userA.ID, Owner: "a@example.com", Title: "Ada Draft",
		IntroMarkdown: "ada-intro", Status: model.NewsletterStatusDraft, CreatedAt: now, UpdatedAt: now,
	})
	insertNewsletter(t, handler.newsletters, model.Newsletter{
		ID: "nl-open", CreatorID: "", Owner: "", Title: "Unclaimed Edition",
		IntroMarkdown: "unclaimed-intro", Status: model.NewsletterStatusDraft, CreatedAt: now, UpdatedAt: now,
	})

	articles := getJSON(t, router, tokenA, http.MethodGet, "/api/articles", "")
	ids := itemIDs(t, articles)
	if !ids["a-private"] || !ids["public-shared"] || !ids["unclaimed"] || ids["b-private"] {
		t.Fatalf("article ids = %#v", ids)
	}
	if strings.Contains(articles, "b-only-secret-7f3a") {
		t.Fatal("article list contains another user's private markdown")
	}

	full := getJSON(t, router, tokenA, http.MethodGet, "/api/articles?view=full", "")
	if strings.Contains(full, "b-only-secret-7f3a") || strings.Contains(full, "B Private Launch") {
		t.Fatal("full article list contains another user's private article")
	}
	own := getJSON(t, router, tokenA, http.MethodGet, "/api/articles/a-private", "")
	if !strings.Contains(own, "a-only-secret") {
		t.Fatalf("own article = %s", own)
	}
	shared := getJSON(t, router, tokenA, http.MethodGet, "/api/articles/public-shared", "")
	if !strings.Contains(shared, "everyone-can-read") {
		t.Fatalf("public article = %s", shared)
	}
	missing := requestWithBearer(t, router, tokenA, http.MethodGet, "/api/articles/b-private", "")
	if missing.Code != http.StatusNotFound || strings.Contains(missing.Body.String(), "b-only-secret-7f3a") {
		t.Fatalf("private article status = %d, body = %s", missing.Code, missing.Body.String())
	}

	newsletters := getJSON(t, router, tokenA, http.MethodGet, "/api/newsletters", "")
	newsletterIDs := itemIDs(t, newsletters)
	if !newsletterIDs["nl-a"] || !newsletterIDs["nl-open"] || newsletterIDs["nl-b"] {
		t.Fatalf("newsletter ids = %#v", newsletterIDs)
	}
	if strings.Contains(newsletters, "bea-only-intro") {
		t.Fatal("newsletter list contains another user's intro")
	}
	gotNewsletter := getJSON(t, router, tokenA, http.MethodGet, "/api/newsletters/nl-a", "")
	if !strings.Contains(gotNewsletter, "ada-intro") {
		t.Fatalf("own newsletter = %s", gotNewsletter)
	}
	hiddenNewsletter := requestWithBearer(t, router, tokenA, http.MethodGet, "/api/newsletters/nl-b", "")
	if hiddenNewsletter.Code != http.StatusNotFound || strings.Contains(hiddenNewsletter.Body.String(), "bea-only-intro") {
		t.Fatalf("hidden newsletter status = %d, body = %s", hiddenNewsletter.Code, hiddenNewsletter.Body.String())
	}

	for _, path := range []string{
		"/api/articles",
		"/api/contacts",
		"/api/headers",
		"/api/report",
		"/api/newsletters/nl-a/preview",
		"/api/newsletters/nl-a/send-now",
		"/api/api-tokens",
		"/api/mcp-tokens",
	} {
		method := http.MethodGet
		body := ""
		switch path {
		case "/api/articles":
			method = http.MethodPost
			body = `{"title":"nope","markdown":"nope","authorId":"subject-a"}`
		case "/api/newsletters/nl-a/send-now":
			method = http.MethodPost
		}
		rec := requestWithBearer(t, router, tokenA, method, path, body)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s status = %d, body = %s", method, path, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), tokenA) {
			t.Fatalf("%s response contains the bearer token", path)
		}
	}

	revoked := requestWithBearer(t, router, tokenB, http.MethodGet, "/api/articles", "")
	if revoked.Code != http.StatusOK {
		t.Fatalf("token B list status = %d, body = %s", revoked.Code, revoked.Body.String())
	}
	revokeMCPToken(t, auth, userB, idB)
	revoked = requestWithBearer(t, router, tokenB, http.MethodGet, "/api/articles", "")
	if revoked.Code != http.StatusUnauthorized || strings.Contains(revoked.Body.String(), tokenB) {
		t.Fatalf("revoked token status = %d, body = %s", revoked.Code, revoked.Body.String())
	}

	auth.sessions = handler.articles.Database().Collection("sessions")
	sessionID, err := auth.createSession(context.Background(), userA, "oauth-access")
	if err != nil {
		t.Fatalf("createSession() error = %v", err)
	}
	sessionReq := httptest.NewRequest(http.MethodGet, "/api/articles", nil)
	sessionReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionID})
	sessionRec := httptest.NewRecorder()
	router.ServeHTTP(sessionRec, sessionReq)
	if sessionRec.Code != http.StatusOK || !strings.Contains(sessionRec.Body.String(), "a-private") || strings.Contains(sessionRec.Body.String(), "b-only-secret-7f3a") {
		t.Fatalf("session list status = %d, body = %s", sessionRec.Code, sessionRec.Body.String())
	}

	templates := httptest.NewRequest(http.MethodGet, "/api/newsletters/templates", nil)
	templates.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionID})
	templatesRec := httptest.NewRecorder()
	router.ServeHTTP(templatesRec, templates)
	if templatesRec.Code != http.StatusOK || !strings.Contains(templatesRec.Body.String(), "default") {
		t.Fatalf("session templates status = %d, body = %s", templatesRec.Code, templatesRec.Body.String())
	}
	tokenTemplates := requestWithBearer(t, router, tokenA, http.MethodGet, "/api/newsletters/templates", "")
	if tokenTemplates.Code != http.StatusUnauthorized {
		t.Fatalf("token templates status = %d, body = %s", tokenTemplates.Code, tokenTemplates.Body.String())
	}

	assertToolsList(t, postWithBearer(t, endpoint, tokenA, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
}

func insertNewsletter(t *testing.T, coll *mongo.Collection, newsletter model.Newsletter) {
	t.Helper()
	if _, err := coll.InsertOne(context.Background(), newsletter); err != nil {
		t.Fatalf("insert newsletter %s: %v", newsletter.ID, err)
	}
}

func requestWithBearer(t *testing.T, handler http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func getJSON(t *testing.T, handler http.Handler, token, method, path, body string) string {
	t.Helper()
	rec := requestWithBearer(t, handler, token, method, path, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s %s status = %d, body = %s", method, path, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func itemIDs(t *testing.T, body string) map[string]bool {
	t.Helper()
	var payload struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("decode items: %v body=%s", err, body)
	}
	ids := make(map[string]bool, len(payload.Items))
	for _, item := range payload.Items {
		ids[item.ID] = true
	}
	return ids
}
