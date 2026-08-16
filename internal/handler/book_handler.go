package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"reading-notes-api/internal/model"
	"reading-notes-api/internal/service"
)

type BookHandler struct {
	books *service.BookService
}

func NewBookHandler(books *service.BookService) *BookHandler {
	return &BookHandler{books: books}
}

func (h *BookHandler) Create(c *gin.Context) {
	var book model.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		respondError(c, service.ErrInvalidInput)
		return
	}
	if err := h.books.Create(c.Request.Context(), &book); err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusCreated, book)
}

func (h *BookHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	book, err := h.books.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, book)
}

func (h *BookHandler) List(c *gin.Context) {
	page, pageSize, err := parsePagination(c)
	if err != nil {
		respondError(c, err)
		return
	}
	books, pagination, err := h.books.List(c.Request.Context(), page, pageSize)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, gin.H{
		"data":       books,
		"pagination": pagination,
	})
}

func (h *BookHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var book model.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		respondError(c, service.ErrInvalidInput)
		return
	}
	book.ID = id
	if err := h.books.Update(c.Request.Context(), &book); err != nil {
		respondError(c, err)
		return
	}
	updated, err := h.books.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, updated)
}

func (h *BookHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := h.books.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
