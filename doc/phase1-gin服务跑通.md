# P1 · Gin 跑通

> 目标：用 Gin 把短链服务的三个接口跑起来，熟悉 Go Web 的基本开发流程。本阶段数据先放内存，不接数据库。

## 交付物

1. **装配与目录**：`cmd/api/main.go` 手动构造 repository → service → handler，注册路由。Go 没有 Spring IOC，依赖在 main 里显式注入。
2. **创建短链** `POST /api/shorten`：入参 `{"url": "..."}`，返回 `{"code": "..."}`；同一 URL 重复提交返回同一短码（幂等。内存阶段先按 URL 查重；落库后由唯一索引兜底）。
3. **跳转** `GET /:code`：查到 302 跳转原链接，查不到返回 404 JSON。
4. **统计** `GET /api/stats/:code`：返回访问量、创建时间。
5. **错误映射**：业务错误 → HTTP 状态码（输入非法 400、不存在 404、内部失败 500）。状态码负责分类，响应体带错误消息；现阶段不额外设计业务错误码。
6. **中间件**：Logger（方法 / 路径 / 耗时 / 状态码）、Recover（`defer` + `recover`，panic 时返回 500，不让进程崩）。

## 机制要点

### Gin 开发流程

- 路由注册、`c.ShouldBindJSON` 绑定入参、`c.Param` 取路径参数、`c.JSON` 写响应。
- `gin.New()` 是空引擎，`gin.Default()` 自带 Logger 和 Recover；本项目自己写中间件，用 `gin.New()`。
- 迁移前先能说清标准库 `http.Handler` / `ServeMux` 的角色，才讲得出 Gin 替你做了什么（路由参数、绑定、响应封装、中间件链）。

### 中间件（洋葱模型）

- `c.Next()` 之前的代码在进入时执行，之后的在返回时执行；调用链 A 前 → B 前 → handler → B 后 → A 后。
- `c.Abort()` 阻断后续 handler，常用于鉴权失败。
- 本质：中间件是包装另一个 Handler 的函数；函数在 Go 里是一等公民，可当参数传、当返回值返回。

### 分层职责

- **handler**：解析请求、调 service、写响应，不写业务判断。
- **service**：业务规则（查重、生成短码），不依赖 HTTP / 框架类型。
- **repository**：数据存取，不做业务判断。
- 接口在 service 与 repository 之间定义，后续内存实现替换为 DB 实现时 service 不用改。

### 错误处理

- error 是返回值，不是异常；调用方必须显式检查。
- `fmt.Errorf` 用 `%w` 包装原始错误形成错误链，`errors.Is` 沿链判断错误类型；`t.Errorf` 只报告测试失败，用 `%v` 显示错误内容（`%w` 仅 `fmt.Errorf` 支持）。
- **error vs panic 边界**：可预期的输入非法、业务失败返回 error；panic 只用于真正无法继续运行的严重异常。数组越界、空指针访问由运行时自动触发 panic，业务代码不拿 panic 代替 error 返回。

## 验收

- `go run ./cmd/api` 起服务，curl 三个接口行为符合预期。
- 重复提交同一 URL 返回同一短码；非法输入返回 400 JSON；handler 里人为 panic 被 Recover 接住返回 500。
- 能讲清：Gin 替标准库做了什么、中间件执行顺序、错误如何映射状态码、为什么 service 不依赖 HTTP 类型。

## 按需查阅

结构体与 JSON tag、JSON 编解码、slice / map 基本用法、`strconv`、`net/http` 处理流程。
