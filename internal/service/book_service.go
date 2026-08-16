package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"reading-notes-api/internal/model"
	"reading-notes-api/internal/repository"
)

type BookService struct {
	books repository.BookRepository
}

func NewBookService(books repository.BookRepository) *BookService {
	return &BookService{books: books}
}

func (s *BookService) Create(ctx context.Context, book *model.Book) error {
	if err := validateBook(book); err != nil {
		return err
	}
	return s.books.Create(context.Background(), book)
}

func (s *BookService) Get(ctx context.Context, id int64) (model.Book, error) {
	if id <= 0 {
		return model.Book{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	book, err := s.books.GetByID(context.Background(), id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Book{}, ErrNotFound
	}
	return book, err
}

func (s *BookService) List(ctx context.Context, page, pageSize int) ([]model.Book, model.Pagination, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	books, total, err := s.books.List(context.Background(), page, pageSize)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	return books, model.NewPagination(page, pageSize, total), nil
}

func (s *BookService) Update(ctx context.Context, book *model.Book) error {
	if book.ID <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateBook(book); err != nil {
		return err
	}
	err := s.books.Update(context.Background(), book)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *BookService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	err := s.books.Delete(context.Background(), id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func validateBook(book *model.Book) error {
	book.Title = strings.TrimSpace(book.Title)
	book.Author = strings.TrimSpace(book.Author)
	book.ReadingStatus = strings.TrimSpace(book.ReadingStatus)
	if book.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if book.Author == "" {
		return fmt.Errorf("%w: author is required", ErrInvalidInput)
	}
	if book.ReadingStatus == "" {
		return fmt.Errorf("%w: reading_status is required", ErrInvalidInput)
	}
	return nil
}

func normalizePagination(page, pageSize int) (int, int, error) {
	if page < 1 {
		return 0, 0, fmt.Errorf("%w: page must be at least 1", ErrInvalidInput)
	}
	if pageSize < 1 {
		return 0, 0, fmt.Errorf("%w: page_size must be at least 1", ErrInvalidInput)
	}
	if pageSize > 100 {
		return 0, 0, fmt.Errorf("%w: page_size must not exceed 100", ErrInvalidInput)
	}
	return page, pageSize, nil
}
