# P2 · 配置 · 日志 · 可观测

> 目标：把写死的参数搬入配置，日志从 `fmt` 换成结构化日志，让服务具备最基本的排查手段。

## 交付物

1. **配置化**：`configs/app.yaml`（端口、服务超时、MySQL DSN），viper 加载，环境变量可覆盖；启动时校验必填项，缺了直接报错退出，不等运行时 nil panic。
2. **结构化日志**：zap（或标准库 `log/slog`），字段化记录 code / url / 耗时 / 错误；全项目 `fmt.Println` 替换为结构化日志。
3. **request id 透传**：中间件生成 request id，放进 context 往下传，每条日志带同一字段；响应头回传 `X-Request-ID` 便于客户端引用。
4. **可观测入口**：pprof 单独绑 `localhost:6060`（不暴露公网），能抓 goroutine / heap / CPU profile。

## 机制要点

### 配置

- 优先级：环境变量 > 配置文件 > 默认值。
- viper 用 `mapstructure` tag 把配置映射到结构体（不是 `yaml` / `json` tag）。
- 缺失必填项在启动阶段失败，避免带病上线。

### 结构化日志

- 价值：级别 + 字段，可被日志系统按字段检索；普通文本日志只能靠 grep。
- 级别：Debug / Info / Warn / Error / Fatal；`logger.Sync()` 负责刷盘。
- 选型：标准库 `slog` 够用就用 slog；需要极致性能或生态用 zap。
- 可恢复错误不要用 `log.Fatal`：它直接 `os.Exit(1)`，不执行 defer，也不适合被复用的库代码。

### context 传值边界

- context 只放请求域小值（request id、trace id），不放业务大对象、数据库连接、请求 body。
- 业务可选参数应该是函数参数，不要塞进 context。

### 可观测与 pprof

- 三件套：日志、指标、链路追踪。本项目先做日志 + pprof，指标 / 链路的接入方式了解即可。
- pprof 看什么：
  - **goroutine**：数量只增不减 = 泄漏；
  - **heap**：内存里什么占得多；
  - **CPU**：热点函数在哪。

## 验收

- 改配置文件或环境变量能改端口；缺必填配置时启动报错。
- 一条请求的所有日志带同一 request id；`fmt` 输出已清理。
- `http://localhost:6060/debug/pprof/` 可访问，能抓到一次 goroutine profile。

## 按需查阅

viper 用法、zap / slog API、`net/http/pprof` 注册方式。
