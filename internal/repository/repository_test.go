package repository_test

import (
	"context"
	"database/sql"
	"testing"

	"reading-notes-api/internal/model"
	"reading-notes-api/internal/repository"
)

func TestBookCRUDAndPagination(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewBookRepository(db)

	book := model.Book{Title: "Go Programming", Author: "Alice", ReadingStatus: "reading"}
	if err := repo.Create(ctx, &book); err != nil {
		t.Fatalf("create book: %v", err)
	}
	if book.ID == 0 || book.CreatedAt.IsZero() || book.UpdatedAt.IsZero() {
		t.Fatalf("book was not populated: %+v", book)
	}

	got, err := repo.GetByID(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book: %v", err)
	}
	if got.Title != book.Title || got.ReadingStatus != "reading" {
		t.Fatalf("unexpected book: %+v", got)
	}

	book.Title = "Go Programming, Second Edition"
	book.ReadingStatus = "finished"
	if err := repo.Update(ctx, &book); err != nil {
		t.Fatalf("update book: %v", err)
	}
	got, err = repo.GetByID(ctx, book.ID)
	if err != nil {
		t.Fatalf("get updated book: %v", err)
	}
	if got.Title != "Go Programming, Second Edition" || got.ReadingStatus != "finished" {
		t.Fatalf("update not persisted: %+v", got)
	}

	second := model.Book{Title: "SQLite Notes", Author: "Bob", ReadingStatus: "want_to_read"}
	if err := repo.Create(ctx, &second); err != nil {
		t.Fatalf("create second book: %v", err)
	}

	books, total, err := repo.List(ctx, 1, 1)
	if err != nil {
		t.Fatalf("list books: %v", err)
	}
	if total != 2 || len(books) != 1 {
		t.Fatalf("unexpected list result: total=%d len=%d", total, len(books))
	}

	if err := repo.Delete(ctx, second.ID); err != nil {
		t.Fatalf("delete book: %v", err)
	}
	if _, err := repo.GetByID(ctx, second.ID); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestNoteFilterAndPagination(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	bookRepo := repository.NewBookRepository(db)
	noteRepo := repository.NewNoteRepository(db)

	book := model.Book{Title: "Gin in Action", Author: "Carol", ReadingStatus: "reading"}
	if err := bookRepo.Create(ctx, &book); err != nil {
		t.Fatalf("create book: %v", err)
	}

	for i, content := range []string{"first", "second", "third"} {
		note := model.Note{
			BookID:        book.ID,
			Content:       content,
			Page:          i + 1,
			Thought:       "thought",
			IsHighlighted: i == 1,
		}
		if err := noteRepo.Create(ctx, &note); err != nil {
			t.Fatalf("create note %d: %v", i, err)
		}
	}

	highlighted := true
	notes, total, err := noteRepo.List(ctx, model.NoteFilter{
		BookID:      book.ID,
		Highlighted: &highlighted,
		Page:        1,
		PageSize:    20,
	})
	if err != nil {
		t.Fatalf("list highlighted notes: %v", err)
	}
	if total != 1 || len(notes) != 1 || notes[0].Content != "second" {
		t.Fatalf("unexpected highlighted notes: total=%d notes=%+v", total, notes)
	}

	notes, total, err = noteRepo.List(ctx, model.NoteFilter{
		BookID:   book.ID,
		Page:     2,
		PageSize: 2,
	})
	if err != nil {
		t.Fatalf("list page two: %v", err)
	}
	if total != 3 || len(notes) != 1 || notes[0].Content != "first" {
		t.Fatalf("unexpected page two: total=%d notes=%+v", total, notes)
	}
}

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := repository.Open(":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	if err := repository.ApplyMigrations(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return db
}
