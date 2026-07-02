package main

import (
	"log"
	"net/http"
	"proxy/internal"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", internal.ProxyHandler)

	loggedMux := internal.Logging(mux)

	if err := http.ListenAndServe(":8080", loggedMux); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
