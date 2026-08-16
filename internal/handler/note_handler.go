package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"reading-notes-api/internal/model"
	"reading-notes-api/internal/service"
)

type NoteHandler struct {
	notes *service.NoteService
}

func NewNoteHandler(notes *service.NoteService) *NoteHandler {
	return &NoteHandler{notes: notes}
}

func (h *NoteHandler) Create(c *gin.Context) {
	var note model.Note
	if err := c.ShouldBindJSON(&note); err != nil {
		respondError(c, service.ErrInvalidInput)
		return
	}
	if err := h.notes.Create(c.Request.Context(), &note); err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusCreated, note)
}

func (h *NoteHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	note, err := h.notes.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, note)
}

func (h *NoteHandler) List(c *gin.Context) {
	page, pageSize, err := parsePagination(c)
	if err != nil {
		respondError(c, err)
		return
	}
	bookID, err := parseOptionalInt64(c.Query("book_id"))
	if err != nil {
		respondError(c, err)
		return
	}
	highlighted, err := parseOptionalBool(c.Query("highlighted"))
	if err != nil {
		respondError(c, err)
		return
	}

	filter := model.NoteFilter{
		BookID:      bookID,
		Highlighted: highlighted,
		Page:        page,
		PageSize:    pageSize,
	}
	notes, pagination, err := h.notes.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, gin.H{
		"data":       notes,
		"pagination": pagination,
	})
}

func (h *NoteHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var note model.Note
	if err := c.ShouldBindJSON(&note); err != nil {
		respondError(c, service.ErrInvalidInput)
		return
	}
	note.ID = id
	if err := h.notes.Update(c.Request.Context(), &note); err != nil {
		respondError(c, err)
		return
	}
	updated, err := h.notes.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, updated)
}

func (h *NoteHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := h.notes.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
