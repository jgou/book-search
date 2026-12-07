package store

import (
	model "book-search/backend/collector/internal/model"
	"database/sql"
	"encoding/json"
	"errors"
)

var ErrNotFound = errors.New("not found")

type Store interface {
	GetAll() ([]*model.Book, error)
	GetByID(id int) (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(id int, book *model.Book) (*model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}
}

func marshalAuthors(authors []string) (string, error) {
	if authors == nil {
		authors = []string{}
	}
	b, err := json.Marshal(authors)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalAuthors(rawAuthors string) ([]string, error) {
	if rawAuthors == "" {
		return []string{}, nil
	}
	var authors []string
	if err := json.Unmarshal([]byte(rawAuthors), &authors); err != nil {
		return nil, err
	}
	return authors, nil
}

func unmarshalAuthorsOrFallback(rawAuthors string, fallbackAuthors []string) []string {
	authors, err := unmarshalAuthors(rawAuthors)
	if err != nil {
		return fallbackAuthors
	}
	return authors
}

func (s *store) GetAll() ([]*model.Book, error) {
	query := "SELECT id, title, authors, COALESCE(first_publish_year, 0), COALESCE(cover_url, ''), COALESCE(isbn, '') FROM books"

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []*model.Book
	for rows.Next() {
		book := &model.Book{}
		var authorsJSON string
		if err := rows.Scan(&book.ID, &book.Title, &authorsJSON, &book.FirstPublishYear, &book.CoverURL, &book.ISBN); err != nil {
			return nil, err
		}
		authors, err := unmarshalAuthors(authorsJSON)
		if err != nil {
			return nil, err
		}
		book.Authors = authors
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, nil
}

func (s *store) GetByID(id int) (*model.Book, error) {
	query := "SELECT id, title, authors, COALESCE(first_publish_year, 0), COALESCE(cover_url, ''), COALESCE(isbn, '') FROM books WHERE id = $1"
	row := s.db.QueryRow(query, id)
	book := &model.Book{}
	var authorsJSON string
	if err := row.Scan(&book.ID, &book.Title, &authorsJSON, &book.FirstPublishYear, &book.CoverURL, &book.ISBN); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound // This is not an error, just means no book found with the given ID
		}
		return nil, err
	}
	authors, err := unmarshalAuthors(authorsJSON)
	if err != nil {
		return nil, err
	}
	book.Authors = authors
	return book, nil
}

func (s *store) Create(book *model.Book) (*model.Book, error) {
	authorsJSON, err := marshalAuthors(book.Authors)
	if err != nil {
		return nil, err
	}
	query := "INSERT INTO books (title, authors, first_publish_year, cover_url, isbn) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	var id int
	if err := s.db.QueryRow(query, book.Title, authorsJSON, book.FirstPublishYear, book.CoverURL, book.ISBN).Scan(&id); err != nil {
		return nil, err
	}
	book.ID = id
	book.Authors = unmarshalAuthorsOrFallback(authorsJSON, book.Authors)
	return book, nil
}

func (s *store) Update(id int, book *model.Book) (*model.Book, error) {
	authorsJSON, err := marshalAuthors(book.Authors)
	if err != nil {
		return nil, err
	}
	query := "UPDATE books SET title=$1, authors=$2, first_publish_year=$3, cover_url=$4, isbn=$5 WHERE id = $6"
	if _, err := s.db.Exec(query, book.Title, authorsJSON, book.FirstPublishYear, book.CoverURL, book.ISBN, id); err != nil {
		return nil, err
	}
	book.ID = id
	return book, nil
}

func (s *store) Delete(id int) error {
	query := "DELETE FROM books WHERE id = $1"
	res, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
