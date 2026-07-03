package main

import (
	"fmt"
	"goxie/internal"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", internal.ProxyHandler)

	loggedMux := internal.Logging(mux)
	authenticatedAndLoggedMux := internal.Authorization(loggedMux)


	fmt.Println("Starting server on port 8080")
	if err := http.ListenAndServe(":8080", authenticatedAndLoggedMux); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
