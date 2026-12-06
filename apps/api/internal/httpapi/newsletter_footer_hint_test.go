package httpapi

import (
	"strings"
	"testing"

	"newsletter/api/internal/model"
)

func TestNewsletterHTMLFallbackHintCoversAllSupportedLanguages(t *testing.T) {
	for _, lang := range model.SupportedArticleLanguages {
		hint, ok := newsletterHTMLFallbackHints[lang]
		if !ok {
			t.Fatalf("missing footer hint for language %q", lang)
		}
		if strings.TrimSpace(hint.Before+hint.Link) == "" || hint.Link == "" {
			t.Fatalf("incomplete footer hint for language %q", lang)
		}
	}
	for _, raw := range []string{"", "xx"} {
		lang := normalizeArticleLanguage(raw, model.LanguageEnglish)
		if got := newsletterHTMLFallbackHintFor(lang); got.Link != "here" {
			t.Fatalf("expected English fallback for %q, got %q", raw, got.Link)
		}
	}
}
