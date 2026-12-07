package main

import (
	"book-search/backend/collector/internal/service"
	"book-search/backend/collector/internal/store"
	"book-search/backend/collector/internal/transport"
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	_ "modernc.org/sqlite"
)

func main() {
	// logger configured at main level
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Connect to the database
	db, err := sql.Open("sqlite", "/data/books.db")
	if err != nil {
		logger.Error("Unable to open the database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create database tables, if they don't exist
	query := `
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			authors TEXT NOT NULL,
			first_publish_year INTEGER,
			cover_url TEXT,
			isbn TEXT
		)
	`
	if _, err := db.Exec(query); err != nil {
		logger.Error("Unable to create the database", "error", err)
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

// curl -X POST -H "Content-Type: application/json" -d '{"title": "Go Programming", "authors": ["John Doe"]}' http://localhost:8000/books
// curl -X GET http://localhost:8000/books
// curl -X PUT -H "Content-Type: application/json" -d '{"title": "Go Programming", "authors": ["John Doe", "Mary Higgins"]}' http://localhost:8000/books/1
// curl -X DELETE http://localhost:8000/books/1
