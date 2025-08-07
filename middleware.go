package main

import (
	"log"
	"net/http"
)

// loggingMiddleware logs all incoming requests with their details
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("=== Authz server received request ===")
		log.Printf("- Method: %s", r.Method)
		log.Printf("- Path: %s", r.URL.Path)
		log.Printf("- Query: %s", r.URL.RawQuery)
		log.Printf("- Headers:")
		for name, values := range r.Header {
			for _, value := range values {
				log.Printf("  %s: %s", name, value)
			}
		}
		log.Printf("=====================================")
		next.ServeHTTP(w, r)
	})
}
