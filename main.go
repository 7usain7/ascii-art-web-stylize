package main

import (
	"ascii-art-web/handlers"
	"log"
	"net/http"
)

func main() {
	// Handle routes
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/ascii-art", handlers.AsciiArtHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
