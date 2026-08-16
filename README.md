# Reading Notes API

A small REST API for managing books and reading notes. It is built with
Go, Gin, and SQLite, using a layered architecture:

- `cmd/server/main.go` application entrypoint
- `internal/config` environment configuration
- `internal/model` domain models
- `internal/repository` SQLite access
- `internal/service` business rules
- `internal/handler` HTTP handlers
- `internal/router` route registration
- `internal/middleware` request middleware
- `migrations` embedded SQL migrations

## Requirements

- Go 1.26

## Run

```sh
go run ./cmd/server
```

The server listens on `:18002` by default. Configuration is available through
environment variables:

- `HTTP_ADDR`, default `:18002`
- `DB_PATH`, default `reading-notes.db`

## API

All endpoints are prefixed with `/api/v1`.

### Books

- `POST /books` create a book
- `GET /books` list books with pagination
- `GET /books/:id` get one book
- `PUT /books/:id` update a book
- `DELETE /books/:id` delete a book and its notes

Book request body:

```json
{
  "title": "The Go Programming Language",
  "author": "Alan A. A. Donovan",
  "reading_status": "reading"
}
```

### Notes

- `POST /notes` create a note
- `GET /notes` list notes
- `GET /notes/:id` get one note
- `PUT /notes/:id` update a note
- `DELETE /notes/:id` delete a note

Note request body:

```json
{
  "book_id": 1,
  "content": "An excerpt from the book",
  "page": 42,
  "thought": "My thought",
  "is_highlighted": true
}
```

List filters:

- `book_id` filter notes by book
- `highlighted=true` filter highlighted notes only
- `page` page number, default `1`
- `page_size` page size, default `20`, maximum `100`

List responses include:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0,
    "total_pages": 0,
    "has_next": false
  }
}
```

All timestamps are returned as UTC RFC3339/ISO8601 strings.

## Test

```sh
go test ./...
```
