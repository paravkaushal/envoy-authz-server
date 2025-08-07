package main

import (
	"log"
	"net/http"
)

// checkHandler handles the authorization check requests
func checkHandler(w http.ResponseWriter, r *http.Request) {
	clientIP := getIPAddress(r)
	log.Printf("Client IP: %s", clientIP)

	isIndian, err := isIPFromIndia(clientIP)
	if err != nil {
		log.Printf("GeoIP lookup failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("GeoIP lookup failed"))
		return
	}

	// if !isIndian {
	// 	log.Printf("Authorization DENIED: Non-Indian IP '%s'", clientIP)
	// 	w.WriteHeader(http.StatusForbidden)
	// 	w.Write([]byte("Forbidden: Access allowed only from India"))
	// 	return
	// }

	if isIndian {
	    log.Printf("Authorization DENIED: Indian IP '%s' blocked", clientIP)
	    w.WriteHeader(http.StatusForbidden)
	    w.Write([]byte("Forbidden: Access from India is blocked"))
	    return
	}

	// Check authentication token
	token := r.Header.Get("x-auth-token")
	if token != "secret123" {
		log.Printf("Authorization DENIED: Invalid token '%s'", token)
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden: Invalid token"))
		return
	}

	log.Printf("Authorization ALLOWED: Valid token & authorized geography")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// catchAllHandler handles requests to unexpected endpoints
func catchAllHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("WARNING: Unexpected endpoint hit: %s", r.URL.Path)
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("Endpoint not found"))
}
