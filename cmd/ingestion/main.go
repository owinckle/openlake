package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"openlake/internal/ingestion"
	"openlake/internal/storage"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env", err)
	}

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := storage.NewPostgresPool(ctx, connString)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL", err)
	}
	defer pool.Close()

	store := storage.NewPostgresStore(pool)

	handler := ingestion.NewHandler(store)

	http.HandleFunc("/health", ingestion.HealthHandler)
	http.HandleFunc("/events", handler.Events)

	fmt.Println("Ingestion service listening on :8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
