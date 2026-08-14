# 带重试的 HTTP 客户端

CLI → RetryClient → Transport；永久错误不应重试。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```
