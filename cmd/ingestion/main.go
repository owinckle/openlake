package main

import (
	"fmt"
	"net/http"

	"openlake/internal/ingestion"
)

func main() {
	http.HandleFunc("/health", ingestion.HealthHandler)
	http.HandleFunc("/events", ingestion.EventsHandler)

	fmt.Println("Ingestion service listening on :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
