# Day9 操作手册 · 配置化与结构化日志

> 目标：把端口、DSN、超时搬进配置文件（viper），把全链路日志从 `fmt` 换成 zap。
> 顺带了解 `go mod` 的细节和工程习惯工具。

---

## 0. 开始前先回答三个问题

1. **为什么配置不能写死？** 本地/测试/生产的环境不同；改配置不用改代码重编译。
2. **为什么不用 `fmt.Println` 打日志？** 没有级别、没有字段、无法按时间/请求过滤，线上排查靠 grep 文本很痛苦。
3. **配置从哪来？** 文件（yaml）+ 环境变量覆盖，优先级：环境变量 > 文件 > 默认值。

---

## 1. viper 读取配置

### 命令

```bash
go get github.com/spf13/viper
```

### 配置文件

`configs/app.yaml`：

```yaml
app:
  name: shorturl
  port: 8080
server:
  read_timeout: 5s
  write_timeout: 10s
mysql:
  dsn: root:root@tcp(127.0.0.1:3306)/shorturl?parseTime=true&loc=Local
```

### 读取

```go
type AppConfig struct {
	Name string `mapstructure:"name"`
	Port int    `mapstructure:"port"`
}
type Config struct {
	App   AppConfig     `mapstructure:"app"`
	MySQL MySQLConfig   `mapstructure:"mysql"`
	Server ServerConfig `mapstructure:"server"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	v.AutomaticEnv() // 支持环境变量覆盖
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

### 要点

- **`mapstructure` tag** 是 viper 用的（不是 `yaml`/`json`）：viper 把 yaml 解成 map 后，再按 tag 映射到结构体。
- 环境变量覆盖要加 `SetEnvPrefix("SHORTURL")` + key 替换规则；或者用 `v.BindEnv("app.port")`。
- **配置校验**：启动时检查必填项，缺了直接报错退出（别等运行时 nil panic）。

### 你要能回答的

- [ ] 为什么 viper 用 `mapstructure` 而不是 `yaml` tag？
- [ ] 配置校验放在启动时有什么好处？

---

## 2. 结构化日志：zap

### 命令

```bash
go get go.uber.org/zap
```

### 初始化

```go
logger, _ := zap.NewProduction() // 或 zap.NewDevelopment()
defer logger.Sync()
```

### 使用

```go
logger.Info("shorten",
	zap.String("code", code),
	zap.String("url", url),
	zap.Duration("cost", time.Since(start)),
)
```

- **字段化**：每个 `zap.String("key", value)` 是一个 JSON 字段，机器可解析（ELK 等）。
- **级别**：`Debug` / `Info` / `Warn` / `Error` / `Fatal`。
- **性能**：zap 用 `zapcore` 和缓冲，比 `fmt`/`log` 快很多；`SugaredLogger` 是易用版本（略慢）。

### 替换策略

- 全项目搜 `fmt.Println` / `fmt.Printf` 换成 `logger.Info/Error`。
- handler 里用 `zap.Logger` 注入（和 repository/service 一样，通过构造函数传）。

### 请求 ID 串联

- 在中间件里生成 `request id`，放进 `context.WithValue`，日志里统一带这个字段。
- 响应头也可以回传 `X-Request-ID`，方便客户端引用。

### `log/slog` 与 zap 对比

- `slog` 是 Go 1.21+ 标准库的结构化日志，接口风格类似 zap。
- 选型：标准库够用就 slog；需要极致性能/生态用 zap。面试能说出这点即可。

### 你要能回答的

- [ ] 结构化日志的价值？和普通字符串日志的区别？
- [ ] `logger.Sync()` 是干嘛的？
- [ ] 为什么不用 `log.Fatal` 处理可恢复错误？（它会 `os.Exit(1)`，不执行 defer，不适合库代码）

---

## 3. `go mod` 细节

### 版本选择：MVS

`go.mod` 里多个依赖要求同一个模块的不同版本时，Go 选**最高**的版本（Minimal Version Selection）。`// indirect` 是你没直接 import 的传递依赖。

### `replace`

```go
replace github.com/foo/bar => ../bar  // 本地调试
```

### `vendor`

`go mod vendor` 把依赖复制到 `vendor/` 目录；构建时优先用 vendor。CI/离线环境常用。

### `go.sum`

记录每个依赖的校验和，防止依赖被篡改（`go mod verify` 检查）。

### 常用命令

```bash
go mod tidy     # 增删依赖、清理不需要的
go mod download # 下载到本地缓存
go list -m all  # 看依赖树
```

### 你要能回答的

- [ ] `go.mod` 和 `go.sum` 各自的作用？
- [ ] MVS 是什么意思？

---

## 4. 工程习惯工具

| 工具 | 作用 |
|---|---|
| `gofmt -w .` | 统一格式（Go 强制风格） |
| `go vet ./...` | 静态检查常见错误 |
| `golangci-lint run` | 集成多种 linter |

建议每天提交前跑一次 `gofmt -w . && go vet ./...`。

---

## 5. 今天的检查清单

- [ ] `configs/app.yaml` 被读取，`main.go` 不再写死端口/DSN
- [ ] 环境变量能覆盖配置
- [ ] 缺必填配置时启动报错
- [ ] 全链路日志换成 zap，带字段
- [ ] 请求 ID 能透传，日志里能看到
- [ ] `go mod tidy` 后 `go.mod` 干净

---

## 6. 今天要记住的问答

1. **配置管理方案？** 文件 + 环境变量 + 默认值，启动时校验。
2. **日志级别怎么定？** Debug 开发、Info 正常、Warn 异常但可恢复、Error 失败需关注。
3. **请求 ID 的作用？** 串起同一请求的所有日志。
4. **`go mod` 的 MVS？** 取最高版本，保证兼容性。
5. **为什么不用 `log.Fatal`？** 直接退出、不执行 defer，且不属于可复用的库代码。

---

## 7. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
