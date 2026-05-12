package middleware

import (
	"log"
	"net/http"
	"time"
)

// RequestLogger logs method, path, and duration for each request.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// HTMXHeaders detects htmx requests and sets appropriate response headers.
func HTMXHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// HX-Request header is set by htmx on every AJAX request
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("Vary", "HX-Request")
		}
		next.ServeHTTP(w, r)
	})
}
