package handler_test

import (
	"net/http"
	"testing"

	"reading-notes-api/internal/model"
)

func TestCreateBookAcceptsNullTimestamps(t *testing.T) {
	engine := newTestRouter(t)
	rec := performJSONRequest(engine, http.MethodPost, "/api/v1/books", map[string]any{
		"title":          "Null Time Book",
		"author":         "Ada",
		"reading_status": "reading",
		"created_at":     nil,
		"updated_at":     nil,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}
	var book model.Book
	decodeJSON(t, rec, &book)
	if book.CreatedAt.IsZero() || book.UpdatedAt.IsZero() {
		t.Fatalf("expected default timestamps, got %+v", book)
	}
}
