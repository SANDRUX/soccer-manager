// Package middleware contains HTTP middleware for auth and localisation.
package middleware

import (
	"context"
	"net/http"
	"strings"
)

type langContextKey struct{}

// I18nMiddleware reads the preferred language from the request and stores it
// in the context so handlers can call middleware.GetLang(r).
func I18nMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		if lang == "" {
			lang = r.Header.Get("Accept-Language")
		}

		// Normalise: strip region suffix (e.g. "ka-GE" → "ka").
		lang = strings.ToLower(strings.SplitN(lang, "-", 2)[0])
		lang = strings.SplitN(lang, ",", 2)[0] // drop quality values like "en,ka;q=0.9"
		lang = strings.TrimSpace(lang)

		if lang != "ka" {
			lang = "en"
		}

		ctx := context.WithValue(r.Context(), langContextKey{}, lang)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetLang returns the language code stored in the request context.
func GetLang(r *http.Request) string {
	if lang, ok := r.Context().Value(langContextKey{}).(string); ok {
		return lang
	}
	return "en"
}
