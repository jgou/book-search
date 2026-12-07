package main_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"book-search/backend/collector/internal/model"
	"book-search/backend/collector/internal/service"
	"book-search/backend/collector/internal/store"
	"book-search/backend/collector/internal/transport"

	_ "modernc.org/sqlite"
)

func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	schema := `
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			authors TEXT NOT NULL,
			first_publish_year INTEGER,
			cover_url TEXT,
			isbn TEXT
		)
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	bookStore := store.New(db)
	bookService := service.New(bookStore, logger)
	bookHandler := transport.New(bookService)

	mux := http.NewServeMux()
	mux.HandleFunc("/books", bookHandler.HandleBooks)
	mux.HandleFunc("/books/", bookHandler.HandleBookById)

	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func TestBookCRUDFlow(t *testing.T) {
	ts := setupTestServer(t)
	client := ts.Client()

	// 1. POST /books
	createBody := []byte(`{"title":"Go Programming","authors":["John Doe"]}`)
	resp, err := client.Post(ts.URL+"/books", "application/json", bytes.NewReader(createBody))
	if err != nil {
		t.Fatalf("POST /books failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected POST status: %d", resp.StatusCode)
	}

	var created model.Book
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created book: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero created book ID")
	}

	// 2. GET /books
	getResp, err := client.Get(ts.URL + "/books")
	if err != nil {
		t.Fatalf("GET /books failed: %v", err)
	}
	defer getResp.Body.Close()

	var books []model.Book
	if err := json.NewDecoder(getResp.Body).Decode(&books); err != nil {
		t.Fatalf("decode books list: %v", err)
	}
	if len(books) != 1 || books[0].Title != "Go Programming" {
		t.Fatalf("unexpected books list: %+v", books)
	}

	// 3. PUT /books/{id}
	itemURL := fmt.Sprintf("%s/books/%d", ts.URL, created.ID)
	updateBody := []byte(`{"title":"Go Programming","authors":["John Doe","Mary Higgins"]}`)
	putReq, err := http.NewRequest(http.MethodPut, itemURL, bytes.NewReader(updateBody))
	if err != nil {
		t.Fatalf("build PUT request: %v", err)
	}
	putReq.Header.Set("Content-Type", "application/json")

	putResp, err := client.Do(putReq)
	if err != nil {
		t.Fatalf("PUT /books/{id} failed: %v", err)
	}
	defer putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected PUT status: %d", putResp.StatusCode)
	}

	// 4. DELETE /books/{id} y verificar que ya no existe
	delReq, err := http.NewRequest(http.MethodDelete, itemURL, nil)
	if err != nil {
		t.Fatalf("build DELETE request: %v", err)
	}
	delResp, err := client.Do(delReq)
	if err != nil {
		t.Fatalf("DELETE /books/{id} failed: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent && delResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected DELETE status: %d", delResp.StatusCode)
	}

	afterDelResp, err := client.Get(itemURL)
	if err != nil {
		t.Fatalf("GET after DELETE failed: %v", err)
	}
	defer afterDelResp.Body.Close()
	if afterDelResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after DELETE, got %d", afterDelResp.StatusCode)
	}
}
