package main

import (
	"book-search/backend/collector/internal/service"
	"book-search/backend/collector/internal/store"
	"book-search/backend/collector/internal/transport"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getConnStr() string {
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		return dbURL
	}
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	pass := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "collector")
	sslmode := getEnv("DB_SSLMODE", "disable")

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, pass, dbname, sslmode)
}

func main() {
	// logger configured at main level
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Connect to the database
	connStr := getConnStr()
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		logger.Error("Unable to open the database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Error("Unable to ping the database", "error", err)
		os.Exit(1)
	}

	// Dependency injection
	bookStore := store.New(db)
	bookService := service.New(bookStore, logger)
	bookHandler := transport.New(bookService)

	// Routing configuration
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookById)

	// Start the service
	if err := http.ListenAndServe(":8000", nil); err != nil {
		logger.Error("Failed to listen for connection", "error", err)
		os.Exit(1)
	}
}
