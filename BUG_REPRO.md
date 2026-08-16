# Bug Repro

## Bug

创建图书时，如果请求体把 `created_at` 和 `updated_at` 传成 `null`，接口直接返回 `400 Bad Request`，无法由服务端生成时间。

## How To Trigger

```bash
go test ./internal/handler -run TestCreateBookAcceptsNullTimestamps -count=1
```

或发送：

```json
{"title":"Null Time Book","author":"Ada","reading_status":"reading","created_at":null,"updated_at":null}
```

## Error

```text
expected 201, got 400 body={"error":"invalid input"}
```
