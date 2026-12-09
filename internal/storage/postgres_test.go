package storage

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestNewPostgresPool(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("failed to load .env %v", err)
	}

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		t.Skip("DATABASE_URL not set")
	}

	pool, err := NewPostgresPool(context.Background(), connString)
	if err != nil {
		t.Fatalf("NewPostgresPool() error: %v", err)
	}

	t.Cleanup(pool.Close)
}
