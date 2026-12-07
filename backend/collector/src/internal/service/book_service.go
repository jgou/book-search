package service

import (
	model "book-search/backend/collector/internal/model"
	store "book-search/backend/collector/internal/store"
	"errors"
	"log/slog"
)

type Service struct {
	store  store.Store
	logger *slog.Logger
}

func New(s store.Store, l *slog.Logger) *Service {
	if l == nil {
		l = slog.Default()
	}
	return &Service{
		store:  s,
		logger: l,
	}
}

func (s *Service) GetAllBooks() ([]*model.Book, error) {
	s.logger.Info("Getting all books")
	books, err := s.store.GetAll()
	if err != nil {
		s.logger.Error("GetAllBooks", "error", err)
		return nil, err
	}
	return books, nil
}

func (s *Service) GetBookByID(id int) (*model.Book, error) {
	return s.store.GetByID(id)
}

func (s *Service) CreateBook(book *model.Book) (*model.Book, error) {
	if book.Title == "" {
		return nil, errors.New("Error creating a book: Title is mandatory.")
	}

	return s.store.Create(book)
}

func (s *Service) UpdateBook(id int, book *model.Book) (*model.Book, error) {
	if book.Title == "" {
		return nil, errors.New("Error updating a book: Title is mandatory.")
	}

	return s.store.Update(id, book)
}

func (s *Service) DeleteBook(id int) error {
	s.logger.Info("Deleting book", "id", id)
	return s.store.Delete(id)
}
