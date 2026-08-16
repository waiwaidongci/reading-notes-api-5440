# Bug Repro

## Bug

传入已经取消的 `context.Context` 后，仓库查询仍返回成功，取消状态没有传播到数据库调用。

## How To Trigger

```bash
go test ./internal/repository -run TestRepositoryHonorsCanceledContext -count=1
```

## Error

```text
--- FAIL: TestRepositoryHonorsCanceledContext
    context_propagation_test.go:20: expected context.Canceled, got <nil>
```
