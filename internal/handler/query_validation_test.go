package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestInvalidQueryInputsReturnBadRequest(t *testing.T) {
	engine := newTestRouter(t)
	paths := []string{
		"/api/v1/books/not-a-number",
		"/api/v1/books?page=not-a-number",
		"/api/v1/notes?book_id=not-a-number",
		"/api/v1/notes?highlighted=not-a-bool",
	}
	for _, path := range paths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

var _ = gin.New
