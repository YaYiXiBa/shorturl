# Day6 操作手册 · 迁移到 Gin + 中间件

> 目标：把手写 `net/http` 的接口迁到 Gin，理解框架替你做了什么，并写出 `Logger` / `Recover` 中间件。
> 这是「框架日」：先对比，再迁移，最后用 `httptest` 测。

---

## 0. 开始前先回答三个问题

1. **Gin 帮你省了什么？** 路由（含路径参数）、参数绑定、JSON 返回、中间件链、recover。
2. **迁移会改业务逻辑吗？** 不该。service / repository 一行不动，只有 handler 层换写法——这正是 Day1 分层的目的。
3. **今天要保留标准库版本吗？** 建议 git 提交后直接替换；如果你担心，可以先保留一个分支/副本。

---

## 1. 先搞清楚标准库的流程

### 为什么先复习

你写过 `mux.HandleFunc("/api/shorten", h)`，现在要看它内部的角色：

| 角色 | 作用 |
|---|---|
| `http.Server` | 监听端口、管理连接、每连接起 goroutine 调 `Handler` |
| `http.Handler` | 接口：`ServeHTTP(ResponseWriter, *Request)` |
| `http.ServeMux` | 路由：按路径分发给具体处理函数 |
| `http.HandlerFunc` | 把普通函数适配成 Handler |

`Handler` 是一个**接口**，所以任何实现了 `ServeHTTP` 的类型都能当 Handler——中间件也是基于这个：**中间件就是一个包装另一个 Handler 的 Handler**。

### 中间件的本质（重要）

```go
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("start", r.URL.Path)
		next.ServeHTTP(w, r)
		log.Println("end", r.URL.Path)
	})
}
```

「函数是一等公民」就体现在这里：handler 可以当参数传、当返回值返回。

### 你要能回答的

- [ ] `http.Handler` 接口只有一个方法，是什么？
- [ ] 中间件为什么能「拦截」请求？

---

## 2. 引入 Gin 并迁移路由

### 动手顺序

```bash
go get github.com/gin-gonic/gin
```

> 你 `go.mod` 已经有 gin；`go get` 会保持版本。

### 迁移要点

```go
r := gin.New() // 不用 gin.Default()，自己加 middleware，避免默认的 Logger 和 Recover 干扰理解

r.POST("/api/shorten", h.Shorten)
r.GET("/:code", h.Redirect)
r.GET("/api/stats/:code", h.Stats)
```

- 路径参数从 `r.PathValue("code")` 变成 `c.Param("code")`。
- 请求体解析从 `json.NewDecoder` 变成 `c.ShouldBindJSON(&req)`（失败返回 error，不 panic）。
- 响应从 `writeJSON` 变成 `c.JSON(http.StatusCreated, ...)`。
- 你之前的 `writeError` 映射仍然可以在 handler 内用，只是写回改用 `c.JSON`。

### Gin 为什么快

- **radix 树**（前缀树）路由匹配，O(路径长度)，不用遍历所有路由。
- 复用 `gin.Context` 对象、减少分配。
- 框架层做了大量零拷贝和预编译。

### 对比标准库

标准库 `ServeMux` 在 Go 1.22+ 也支持 `GET /{code}` 模式匹配，所以「路由参数」已经不是 Gin 的独占优势；Gin 的优势在绑定、校验、中间件、生态。

### 你要能回答的

- [ ] radix 树和 map 查路由有什么不同？
- [ ] `gin.Default()` 和 `gin.New()` 的区别？

---

## 3. 中间件：`Logger` 与 `Recover`

### 这一句在说什么

- `Logger`：记录每个请求的方法、路径、状态码、耗时。
- `Recover`：handler panic 时接住，返回 500 而不是让连接崩掉。

### 洋葱模型与 `c.Next()`

```go
r.Use(func(c *gin.Context) {
	log.Println("进入")
	c.Next()          // 执行后续中间件和 handler
	log.Println("退出")
})
```

- `c.Next()` 之前的代码在「进入」时执行，之后的在「返回」时执行。
- 调用链是洋葱：A 前 → B 前 → handler → B 后 → A 后。
- `c.Abort()` 停止后续执行（比如鉴权失败）。

### Recover 关键点

`recover()` 只在 `defer` 中有效，且只对**同一个 goroutine** 的 panic 有效。所以 Recover 中间件必须是：

```go
defer func() {
	if err := recover(); err != nil {
		c.AbortWithStatusJSON(500, gin.H{"error": "internal error"})
	}
}()
```

### 你要能回答的

- [ ] `c.Next()` 前后的执行时序是什么？
- [ ] 为什么 `recover` 必须写在 `defer` 中？在别的 goroutine panic 能接住吗？

---

## 4. 参数绑定与校验

### 这一句在说什么

「参数绑定与 `binding` 校验」= 用结构体 tag 声明约束，Gin 通过反射校验：

```go
type CreateRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	...
}
```

### 注意

- `binding:"required"` 在字段是空字符串时不通过；`url` 校验是内置规则。
- 我们的业务校验（http/https、长度）仍在 `ValidateURL` 里——**framework 校验输入形状，业务校验规则**，别把业务规则塞进 tag。
- 这是反射的典型应用（Day8 会讲它怎么读 tag）。

### 你要能回答的

- [ ] `binding` 校验依赖什么机制？（反射 + validator 库）
- [ ] 业务规则校验为什么不该全放 tag 里？

---

## 5. 用 `httptest` 测 handler

### 这一句在说什么

「用 `httptest` 给 handler 写测试（标准库风格，不依赖数据库）」= 不真的起端口，用 `httptest.NewRecorder` 记录响应：

```go
func TestShorten(t *testing.T) {
	r := gin.New()
	h := handler.New(svc)
	r.POST("/api/shorten", h.Shorten)

	req := httptest.NewRequest("POST", "/api/shorten", strings.NewReader(`{"url":"https://example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 201 {
		t.Fatalf("status = %d, want 201", w.Code)
	}
}
```

### 为什么不用真的 `ListenAndServe`

- 测试更快、更稳定、不占端口。
- 依赖的 service 可以用假实现（Day5 的接口抽象在这里派上用场）。

### http.Server 超时字段

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           r,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      10 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

- `http.Client` **默认没有超时**，调外部服务要自己设——Day7 会用。

### 你要能回答的

- [ ] `httptest.NewRecorder` 干了什么？
- [ ] 为什么 `http.Client` 默认不设超时是危险的？

---

## 6. 今天的检查清单

- [ ] 所有接口迁到 Gin：`POST /api/shorten`、`GET /:code`、`GET /api/stats/:code`
- [ ] `Logger` 中间件输出方法、路径、状态、耗时
- [ ] `Recover` 中间件：故意在一个 handler 里 panic，返回 500 而不是进程退出
- [ ] `ShouldBindJSON` 配合 `binding` tag 能拒绝非法输入
- [ ] `httptest` 至少测一个 handler
- [ ] 你能说清中间件执行顺序、`c.Next()`、radix 路由

---

## 7. 今天要记住的问答

1. **Gin 为什么快？** radix 树路由 + 对象复用 + 高性能 JSON 库。
2. **中间件顺序？** 注册顺序即进入顺序，退出顺序相反（洋葱）。
3. **`c.Next()` 前后代码何时执行？** 前在进入时，后在下一个处理完后。
4. **`gin.Default()` 和 `gin.New()` 区别？** 前者自带 Logger 和 Recover，后者是空的。
5. **`c.Abort()` 做什么？** 阻止后续 handler 执行，常用于鉴权失败。

---

## 8. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
