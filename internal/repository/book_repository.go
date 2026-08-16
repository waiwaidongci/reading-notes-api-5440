package repository

import (
	"context"
	"database/sql"
	"errors"

	"reading-notes-api/internal/model"
)

type BookRepository interface {
	Create(ctx context.Context, book *model.Book) error
	GetByID(ctx context.Context, id int64) (model.Book, error)
	List(ctx context.Context, page, pageSize int) ([]model.Book, int64, error)
	Update(ctx context.Context, book *model.Book) error
	Delete(ctx context.Context, id int64) error
}

type bookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) Create(ctx context.Context, book *model.Book) error {
	now := model.Now()
	if book.CreatedAt.IsZero() {
		book.CreatedAt = now
	}
	if book.UpdatedAt.IsZero() {
		book.UpdatedAt = now
	}
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO books (title, author, reading_status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?)`,
		book.Title, book.Author, book.ReadingStatus, book.CreatedAt, book.UpdatedAt,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	book.ID = id
	return nil
}

func (r *bookRepository) GetByID(ctx context.Context, id int64) (model.Book, error) {
	var book model.Book
	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, author, reading_status, created_at, updated_at
		 FROM books WHERE id = ?`, id,
	).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.ReadingStatus,
		&book.CreatedAt,
		&book.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Book{}, ErrNotFound
	}
	if err != nil {
		return model.Book{}, err
	}
	return book, nil
}

func (r *bookRepository) List(ctx context.Context, page, pageSize int) ([]model.Book, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM books`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, author, reading_status, created_at, updated_at
		 FROM books ORDER BY id DESC LIMIT ? OFFSET ?`, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := make([]model.Book, 0)
	for rows.Next() {
		var book model.Book
		if err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.ReadingStatus,
			&book.CreatedAt,
			&book.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return books, total, nil
}

func (r *bookRepository) Update(ctx context.Context, book *model.Book) error {
	book.UpdatedAt = model.Now()
	result, err := r.db.ExecContext(ctx,
		`UPDATE books SET title = ?, author = ?, reading_status = ?, updated_at = ?
		 WHERE id = ?`,
		book.Title, book.Author, book.ReadingStatus, book.UpdatedAt, book.ID,
	)
	if err != nil {
		return err
	}
	return rowsAffectedOrNotFound(result, ErrNotFound)
}

func (r *bookRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return rowsAffectedOrNotFound(result, ErrNotFound)
}
