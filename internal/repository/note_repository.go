package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"reading-notes-api/internal/model"
)

type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error
	GetByID(ctx context.Context, id int64) (model.Note, error)
	List(ctx context.Context, filter model.NoteFilter) ([]model.Note, int64, error)
	Update(ctx context.Context, note *model.Note) error
	Delete(ctx context.Context, id int64) error
}

type noteRepository struct {
	db *sql.DB
}

func NewNoteRepository(db *sql.DB) NoteRepository {
	return &noteRepository{db: db}
}

func (r *noteRepository) Create(ctx context.Context, note *model.Note) error {
	now := model.Now()
	if note.CreatedAt.IsZero() {
		note.CreatedAt = now
	}
	if note.UpdatedAt.IsZero() {
		note.UpdatedAt = now
	}
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO notes (book_id, content, page, thought, is_highlighted, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		note.BookID, note.Content, note.Page, note.Thought, boolToInt(note.IsHighlighted), note.CreatedAt, note.UpdatedAt,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	note.ID = id
	return nil
}

func (r *noteRepository) GetByID(ctx context.Context, id int64) (model.Note, error) {
	note, err := scanNote(r.db.QueryRowContext(ctx,
		`SELECT id, book_id, content, page, thought, is_highlighted, created_at, updated_at
		 FROM notes WHERE id = ?`, id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Note{}, ErrNotFound
	}
	return note, err
}

func (r *noteRepository) List(ctx context.Context, filter model.NoteFilter) ([]model.Note, int64, error) {
	where, args := noteWhere(filter)

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, book_id, content, page, thought, is_highlighted, created_at, updated_at
		 FROM notes`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	notes := make([]model.Note, 0)
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, 0, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return notes, total, nil
}

func (r *noteRepository) Update(ctx context.Context, note *model.Note) error {
	note.UpdatedAt = model.Now()
	result, err := r.db.ExecContext(ctx,
		`UPDATE notes SET book_id = ?, content = ?, page = ?, thought = ?, is_highlighted = ?, updated_at = ?
		 WHERE id = ?`,
		note.BookID, note.Content, note.Page, note.Thought, boolToInt(note.IsHighlighted), note.UpdatedAt, note.ID,
	)
	if err != nil {
		return err
	}
	return rowsAffectedOrNotFound(result, ErrNotFound)
}

func (r *noteRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return rowsAffectedOrNotFound(result, ErrNotFound)
}

func noteWhere(filter model.NoteFilter) (string, []any) {
	var where []string
	var args []any
	if filter.BookID > 0 {
		where = append(where, "book_id = ?")
		args = append(args, filter.BookID)
	}
	if filter.Highlighted != nil {
		where = append(where, "is_highlighted = ?")
		args = append(args, boolToInt(*filter.Highlighted))
	}
	if len(where) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(where, " AND "), args
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNote(scanner rowScanner) (model.Note, error) {
	var note model.Note
	var highlighted int
	err := scanner.Scan(
		&note.ID,
		&note.BookID,
		&note.Content,
		&note.Page,
		&note.Thought,
		&highlighted,
		&note.CreatedAt,
		&note.UpdatedAt,
	)
	if err != nil {
		return model.Note{}, err
	}
	note.IsHighlighted = highlighted != 0
	return note, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func rowsAffectedOrNotFound(result sql.Result, target error) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return target
	}
	return nil
}
