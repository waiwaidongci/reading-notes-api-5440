package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"reading-notes-api/internal/handler"
	"reading-notes-api/internal/model"
	"reading-notes-api/internal/repository"
	"reading-notes-api/internal/router"
	"reading-notes-api/internal/service"
)

type noteListResponse struct {
	Data       []model.Note     `json:"data"`
	Pagination model.Pagination `json:"pagination"`
}

func TestAPIWorkflow(t *testing.T) {
	engine := newTestRouter(t)

	rec := performJSONRequest(engine, http.MethodPost, "/api/v1/books", map[string]any{
		"title":          "The Go Programming Language",
		"author":         "Alan A. A. Donovan",
		"reading_status": "reading",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create book status=%d body=%s", rec.Code, rec.Body.String())
	}
	var book model.Book
	decodeJSON(t, rec, &book)
	if book.ID == 0 || book.Title == "" {
		t.Fatalf("unexpected book response: %+v", book)
	}

	notes := []map[string]any{
		{"book_id": book.ID, "content": "clear prose", "page": 12, "thought": "keep", "is_highlighted": false},
		{"book_id": book.ID, "content": "interface design", "page": 34, "thought": "important", "is_highlighted": true},
		{"book_id": book.ID, "content": "goroutines", "page": 56, "thought": "revisit", "is_highlighted": true},
	}
	noteIDs := make([]int64, 0, len(notes))
	for _, input := range notes {
		rec := performJSONRequest(engine, http.MethodPost, "/api/v1/notes", input)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create note status=%d body=%s", rec.Code, rec.Body.String())
		}
		var note model.Note
		decodeJSON(t, rec, &note)
		noteIDs = append(noteIDs, note.ID)
	}

	rec = performJSONRequest(engine, http.MethodGet, "/api/v1/notes?book_id="+itoa(book.ID)+"&page=1&page_size=2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list notes status=%d body=%s", rec.Code, rec.Body.String())
	}
	var pageOne noteListResponse
	decodeJSON(t, rec, &pageOne)
	if pageOne.Pagination.Total != 3 || pageOne.Pagination.Page != 1 || pageOne.Pagination.TotalPages != 2 || len(pageOne.Data) != 2 {
		t.Fatalf("unexpected page one: %+v", pageOne)
	}

	rec = performJSONRequest(engine, http.MethodGet, "/api/v1/notes?highlighted=true&page_size=10", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list highlighted status=%d body=%s", rec.Code, rec.Body.String())
	}
	var highlighted noteListResponse
	decodeJSON(t, rec, &highlighted)
	if highlighted.Pagination.Total != 2 || len(highlighted.Data) != 2 {
		t.Fatalf("unexpected highlighted notes: %+v", highlighted)
	}

	rec = performJSONRequest(engine, http.MethodPut, "/api/v1/notes/"+itoa(noteIDs[0]), map[string]any{
		"book_id":        book.ID,
		"content":        "clear prose, updated",
		"page":           13,
		"thought":        "revised",
		"is_highlighted": false,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update note status=%d body=%s", rec.Code, rec.Body.String())
	}
	var updatedNote model.Note
	decodeJSON(t, rec, &updatedNote)
	if updatedNote.Content != "clear prose, updated" || updatedNote.Page != 13 {
		t.Fatalf("unexpected updated note: %+v", updatedNote)
	}

	rec = performJSONRequest(engine, http.MethodDelete, "/api/v1/notes/"+itoa(noteIDs[1]), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete note status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = performJSONRequest(engine, http.MethodDelete, "/api/v1/books/"+itoa(book.ID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete book status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = performJSONRequest(engine, http.MethodGet, "/api/v1/notes?book_id="+itoa(book.ID), nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("filter by deleted book status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func newTestRouter(t *testing.T) *gin.Engine {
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

	bookRepo := repository.NewBookRepository(db)
	noteRepo := repository.NewNoteRepository(db)
	bookService := service.NewBookService(bookRepo)
	noteService := service.NewNoteService(noteRepo, bookRepo)
	bookHandler := handler.NewBookHandler(bookService)
	noteHandler := handler.NewNoteHandler(noteService)

	return router.New(bookHandler, noteHandler)
}

func performJSONRequest(engine *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, _ := json.Marshal(body)
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response %s: %v", rec.Body.String(), err)
	}
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
