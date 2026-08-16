# Bug Repro

## Bug

访问不存在的图书或笔记详情时返回 `500 Internal Server Error`，而不是 `404 Not Found`。

## How To Trigger

```bash
go test ./internal/handler -run 'TestMissingBookReturnsNotFound|TestMissingNoteReturnsNotFound' -count=1
```

或向任意未创建资源发起请求：

```http
GET /api/v1/books/999
GET /api/v1/notes/999
```

## Error

```text
expected 404 for missing book, got 500 body={"error":"book 999: sql: no rows in result set"}
expected 404 for missing note, got 500 body={"error":"note 999: sql: no rows in result set"}
```
