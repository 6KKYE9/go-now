# go-now

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

打印当前时间，零依赖。本地时间、UTC、Unix 时间戳、RFC3339 一次给全。

## 用法

```bash
go run .
go run . -u    # 强调用 UTC（其实本地和 UTC 都会打）
```

做脚本时取时间戳挺方便，比如 `go run . | grep Unix`。
