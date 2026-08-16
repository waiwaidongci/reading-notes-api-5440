package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMissingBookReturnsNotFound(t *testing.T) {
	engine := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/books/999", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing book, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMissingNoteReturnsNotFound(t *testing.T) {
	engine := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notes/999", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing note, got %d body=%s", rec.Code, rec.Body.String())
	}
}

var _ = gin.New
