# Bug Repro

## Bug

数据库中存在图书记录，但分页列表返回的 `data` 为空数组；分页总数仍保持正确。

## How To Trigger

```bash
go test ./internal/repository -run TestBookCRUDAndPagination -count=1
go test ./internal/handler -run TestAPIWorkflow -count=1
```

## Error

```text
--- FAIL: TestBookCRUDAndPagination
    repository_test.go:56: unexpected list result: total=2 len=0

--- FAIL: TestAPIWorkflow
    handler_test.go:65: unexpected page one: {Data:[] Pagination:{Page:1 PageSize:2 Total:3 TotalPages:2 HasNext:true}}
```
