package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/check/", checkHandler)
	mux.HandleFunc("/", catchAllHandler)

	loggedMux := loggingMiddleware(mux)

	log.Println("Authz server listening on :9000...")
	log.Fatal(http.ListenAndServe(":9000", loggedMux))
}
