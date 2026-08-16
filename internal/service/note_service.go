package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"reading-notes-api/internal/model"
	"reading-notes-api/internal/repository"
)

type NoteService struct {
	notes repository.NoteRepository
	books repository.BookRepository
}

func NewNoteService(notes repository.NoteRepository, books repository.BookRepository) *NoteService {
	return &NoteService{notes: notes, books: books}
}

func (s *NoteService) Create(ctx context.Context, note *model.Note) error {
	if err := validateNote(note); err != nil {
		return err
	}
	if err := s.ensureBookExists(context.Background(), note.BookID); err != nil {
		return err
	}
	return s.notes.Create(context.Background(), note)
}

func (s *NoteService) Get(ctx context.Context, id int64) (model.Note, error) {
	if id <= 0 {
		return model.Note{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	note, err := s.notes.GetByID(context.Background(), id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Note{}, ErrNotFound
	}
	return note, err
}

func (s *NoteService) List(ctx context.Context, filter model.NoteFilter) ([]model.Note, model.Pagination, error) {
	page, pageSize, err := normalizePagination(filter.Page, filter.PageSize)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	filter.Page = page
	filter.PageSize = pageSize

	if filter.BookID < 0 {
		return nil, model.Pagination{}, fmt.Errorf("%w: book_id must not be negative", ErrInvalidInput)
	}
	if filter.BookID > 0 {
		if err := s.ensureBookExists(context.Background(), filter.BookID); err != nil {
			return nil, model.Pagination{}, err
		}
	}

	notes, total, err := s.notes.List(context.Background(), filter)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	return notes, model.NewPagination(page, pageSize, total), nil
}

func (s *NoteService) Update(ctx context.Context, note *model.Note) error {
	if note.ID <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateNote(note); err != nil {
		return err
	}
	if err := s.ensureBookExists(context.Background(), note.BookID); err != nil {
		return err
	}
	err := s.notes.Update(context.Background(), note)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *NoteService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	err := s.notes.Delete(context.Background(), id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *NoteService) ensureBookExists(ctx context.Context, bookID int64) error {
	_, err := s.books.GetByID(context.Background(), bookID)
	if errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("%w: book_id %d does not exist", ErrInvalidInput, bookID)
	}
	return err
}

func validateNote(note *model.Note) error {
	note.Content = strings.TrimSpace(note.Content)
	note.Thought = strings.TrimSpace(note.Thought)
	if note.BookID <= 0 {
		return fmt.Errorf("%w: book_id must be positive", ErrInvalidInput)
	}
	if note.Content == "" {
		return fmt.Errorf("%w: content is required", ErrInvalidInput)
	}
	if note.Page < 0 {
		return fmt.Errorf("%w: page must not be negative", ErrInvalidInput)
	}
	return nil
}
