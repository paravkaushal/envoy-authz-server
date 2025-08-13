package main

import (
	"log"
	"net/http"
)

// checkHandler handles the authorization check requests
func checkHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("x-auth-token")
	if token != "secret123" {
		log.Printf("Authorization DENIED: Invalid token '%s'", token)
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden: Invalid token"))
		return
	}

	log.Printf("Authorization ALLOWED: Valid token")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// catchAllHandler handles requests to unexpected endpoints
func catchAllHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("WARNING: Unexpected endpoint hit: %s", r.URL.Path)
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("Endpoint not found"))
}
