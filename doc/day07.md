# Day7 操作手册 · 请求链路：超时、取消与 context

> 目标：给「请求处理」加上超时控制，让慢操作能提前退出，而不是把请求和 goroutine 一直挂在那里。
> 今天的主角是 `context`——Go 里传递取消信号的标准方式。

---

## 0. 开始前先回答三个问题

1. **为什么需要超时？** 下游慢（DB、外部接口）时，不设超时就会无限等待，占着 goroutine 和连接。
2. **取消信号怎么传下去？** 用 `context.Context` 一路作为第一个参数传：handler → service → repository。
3. **context 里能放什么？** 取消信号、超时、请求域的小值（trace id 等）。**不放业务大对象、不放数据库连接**。

---

## 1. `context.Context` 的四个方法

### 接口定义

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}   // 取消时关闭的 channel
	Err() error              // 取消原因：Canceled / DeadlineExceeded
	Value(key any) any       // 取请求域的值
}
```

### 三个派生函数

```go
ctx, cancel := context.WithCancel(parent)          // 手动取消
ctx, cancel := context.WithTimeout(parent, 2*time.Second) // 超时
ctx, cancel := context.WithDeadline(parent, t)     // 截止时间
defer cancel() // 必须调用，否则父 context 会保留子 context 直到超时（内存泄漏）
```

### 根 context 从哪来

`context.Background()` 或 `context.TODO()`，作为整个请求链的起点。`http.Request` 里自带 `r.Context()`，所以 handler 里直接拿它就行。

### 你要能回答的

- [ ] `WithCancel` 返回的 `cancel` 不调用会怎样？
- [ ] `ctx.Done()` 关闭时，`ctx.Err()` 返回什么？

---

## 2. 动手：在 request 里设超时

### 这一句在说什么

「请求进来时创建 `context.WithTimeout`，一路传递到 repository」：

```go
func (h *Handler) Redirect(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	u, err := h.svc.Resolve(ctx, c.Param("code"))
	...
}
```

`c.Request.Context()` 是 Gin 里拿请求 context 的方式（Gin 的 `c` 有自己的 `context.Context`，别和 `context.Context` 搞混）。

### 为什么在 handler 设定时

请求级别的时间预算，从这里开始往下传。service / repository **不应该自己设超时**（它们不知道调用方愿意等多久），只负责监听。

### 你要能回答的

- [ ] 为什么 cancel 要 `defer`？
- [ ] Gin 的 `*gin.Context` 和 `context.Context` 是同一个东西吗？

---

## 3. repository 里监听取消

### 这一句在说什么

「在 repository 里 `select` 监听 `ctx.Done()`，超时提前返回」：

```go
func (r *memRepository) GetByCode(ctx context.Context, code string) (*model.ShortURL, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	// 正常逻辑
}
```

### `select` 的三种行为（重点）

| 情况 | 行为 |
|---|---|
| 没有 `default`，所有 case 阻塞 | 一直等到有 case 就绪 |
| 有 `default` | 都不就绪时立刻走 `default`（非阻塞） |
| 某个 channel 已关闭 | 该 case 立即就绪（读到零值） |
| channel 为 nil | 该 case 永远不就绪（阻塞） |

### `default` 的用法

如果你不想阻塞等待，加 `default` 表示「现在没有取消就继续」。

但注意：如果下游是「可能长时间等待」的调用（真实 DB 查询、HTTP 调用），应该把 `ctx` 传下去而不是只在入口检查一次——**取消要贯穿整条链路**。

### 模拟慢操作

```go
func slow(ctx context.Context) error {
	select {
	case <-time.After(5 * time.Second):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

### 你要能回答的

- [ ] `select` 里某个 channel 为 nil 会怎样？
- [ ] 超时后下游真的停止了吗？如果不停止会怎样？（goroutine 泄漏）

---

## 4. `time.After` 在循环里的坑

### 这一句在说什么

`time.After(d)` 返回一个 channel，`d` 后发送一个时间。**在循环里每次都 `time.After` 会创建 timer，不回收**（在 Go 1.23 之前），长时间运行会泄漏。

### 正确姿势

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()
for {
	select {
	case <-ticker.C:
	case <-ctx.Done():
		return
	}
}
```

用 `NewTicker` / `NewTimer` 并 `Stop()`，而不是循环里反复 `time.After`。

### 你要能回答的

- [ ] `time.After` 和 `NewTimer` 的区别？
- [ ] 为什么循环里 `time.After` 会泄漏？

---

## 5. context 里到底该放什么

### 不要放的东西

- 大对象（数据库连接、请求 body、用户结构体）。
- 可选参数——它们应该是函数参数。

### 可以放的

- 请求域的小值：trace id、request id，用于日志串联（Day9 会用到）。

### 为什么

context 会顺着调用链传递，塞业务对象会让「数据流」变成隐式依赖，也让任何一层都依赖这个 context 的内容。

### 你要能回答的

- [ ] 为什么「不要用 context 传业务参数」？
- [ ] 什么时候用 `context.WithValue` 合理？

---

## 6. 今天的检查清单

- [ ] handler 里创建 `WithTimeout`，service/repository 一路接 `ctx`
- [ ] 在 repository 里 `select` 监听 `Done()`，超时返回 `context.DeadlineExceeded`
- [ ] 写一个慢操作 demo，验证超时后返回
- [ ] 你能说清 `select` 的 nil channel / 已关闭 channel / default 三种情况
- [ ] 你能说清 `defer cancel()` 为什么必须有

---

## 7. 今天要记住的问答

1. **context 的设计目的是什么？** 在 goroutine 树里传递取消信号、超时和请求域值。
2. **超时后下游是否真的停止？** 只有下游自己也监听 `ctx.Done()` 或把 ctx 传给下层（DB driver 会尊重 ctx）才真正停止；否则只是上游不等了，下游还在跑。
3. **goroutine 泄漏的典型场景？** 无缓冲 channel 没人接收、`select` 没有退出路径、下游无视 ctx。
4. **`time.After` 的坑？** 循环里重复创建 timer 不回收。

---

## 8. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
