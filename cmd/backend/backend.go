package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.String("port", "8081", "port to listen on")
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from backend :%s: %s (X-Forwarded-For: %s)\n",
			*port, r.URL.Path, r.Header.Get("X-Forwarded-For"))
	})

	log.Printf("backend listening on :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
