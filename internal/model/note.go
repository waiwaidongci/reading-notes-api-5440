package model

type Note struct {
	ID            int64  `json:"id"`
	BookID        int64  `json:"book_id"`
	Content       string `json:"content"`
	Page          int    `json:"page"`
	Thought       string `json:"thought"`
	IsHighlighted bool   `json:"is_highlighted"`
	CreatedAt     Time   `json:"created_at"`
	UpdatedAt     Time   `json:"updated_at"`
}

type NoteFilter struct {
	BookID      int64
	Highlighted *bool
	Page        int
	PageSize    int
}
