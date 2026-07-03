package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello from backend: %s\n", r.URL.Path)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8081", nil)

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
	fmt.Println("Backend is running on port 8081")

}
