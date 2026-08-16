# Bug Repro

## Bug

多个非法入参场景返回 `500 Internal Server Error`，预期应为 `400 Bad Request`。

## How To Trigger

```bash
go test ./internal/handler -run TestInvalidQueryInputsReturnBadRequest -count=1
```

或请求：

```http
GET /api/v1/books/not-a-number
GET /api/v1/books?page=not-a-number
GET /api/v1/notes?book_id=not-a-number
GET /api/v1/notes?highlighted=not-a-bool
```

## Error

```text
/api/v1/books/not-a-number: expected 400, got 500 body={"error":"id must be a positive integer"}
```
