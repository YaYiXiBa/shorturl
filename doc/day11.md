# Day11 操作手册 · 优雅关闭与一阶段复盘

> 目标：服务收到终止信号时，先把在途请求处理完再退出；同时把全链路走查一遍，并接上 pprof。
> 今天还集中复习 defer 的三个高频面试点。

---

## 0. 开始前先回答三个问题

1. **为什么优雅关闭重要？** 发版/重启时如果直接杀进程，正在处理的请求会失败、写一半的数据会丢。
2. **怎么知道有人要关闭？** 监听 `SIGINT`（Ctrl+C）和 `SIGTERM`（`docker stop`、`k8s` 发来的）。
3. **怎么等？** `srv.Shutdown(ctx)` 停止接收新连接并等现有请求完成。

---

## 1. 优雅关闭流程

### 这一句在说什么

「监听 `SIGINT`/`SIGTERM`，`srv.Shutdown(ctx)` 等待在途请求」：

```go
func main() {
	// ... 装配 r、h、svc、repo
	srv := &http.Server{Addr: ":8080", Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server exited")
}
```

### 关键点

- `ListenAndServe` 放 goroutine 里，否则主 goroutine 会阻塞，收不到信号。
- `signal.Notify` 注册要接收的信号；`<-quit` 阻塞等信号。
- `Shutdown(ctx)` 的 ctx 是**超时上限**：5 秒内优雅完成，否则强制退出。
- 关闭时要**停止后台 goroutine**（例如异步刷计数），否则它们可能仍在跑。

### 关闭时把内存数据刷一下

如果 Day8 之后还有内存缓冲（比如异步计数），在 shutdown 里先把数据 flush 到 MySQL 再退出。今天可以用一个模拟的 `flusher` 演示。

### 你要能回答的

- [ ] `srv.Shutdown` 和 `os.Exit` 的区别？
- [ ] 为什么 ListenAndServe 要放 goroutine？
- [ ] `context.WithTimeout` 在 Shutdown 里的作用？

---

## 2. defer 三问（面试高频）

### 问 1：执行顺序是什么？

**后进先出（LIFO）**：

```go
defer fmt.Println("1")
defer fmt.Println("2")
defer fmt.Println("3")
// 输出 3 2 1
```

### 问 2：参数什么时候求值？

**在 defer 语句执行时**求值，不是函数返回时：

```go
x := 1
defer fmt.Println(x) // 这里就确定了 1
x = 2
// 输出 1
```

### 问 3：defer 修改具名返回值？

**具名返回值可以被 defer 修改**（defer 在 return 赋值之后、真正返回之前执行）：

```go
func f() (n int) {
	defer func() { n++ }()
	return 1
}
// 返回 2
```

### 额外：`defer` 在 `os.Exit` 时不会执行

`os.Exit` 直接终止进程，不跑 defer。所以别依赖 defer 做清理却用 `os.Exit` 退出。

### defer 底层

- Go 1.14 前：defer 记录存在 `_defer` 链表中，开销较大。
- Go 1.14+：**open-coded defer**，编译器把 defer 直接展开成条件判断，快很多（性能只略慢于直接调用）。
- 有 `recover` 的 defer、或在循环里的 defer 可能退回链表实现。

### 你要能回答的

- [ ] defer 参数求值时机？
- [ ] 为什么能修改具名返回值？
- [ ] open-coded defer 是什么？

---

## 3. pprof 排查

### 接入

```go
import _ "net/http/pprof"

mux.HandleFunc("/debug/pprof/", pprof.Index) // 或用默认注册
```

标准做法：单独起一个 debug 端口（别暴露到公网）：

```go
go func() {
	_ = http.ListenAndServe("localhost:6060", nil)
}()
```

### 使用

```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine
go tool pprof http://localhost:6060/debug/pprof/heap
go tool pprof http://localhost:6060/debug/pprof/profile   # CPU 30 秒采样
```

- **goroutine profile**：看有没有泄漏（数量只增不减的 goroutine）。
- **heap**：看内存里什么占得多。
- **CPU**：看热点函数。

### 常见 goroutine 泄漏场景

- 往无缓冲 channel 发送但没人接收。
- `select` 没有退出分支，ctx 也不取消。
- 启动的 goroutine 等一个永远不会关闭的 channel。

### 你要能回答的

- [ ] 用什么发现 goroutine 泄漏？pprof 里看什么？
- [ ] CPU 和 heap profile 的差别？

---

## 4. 全链路走查

按 `main.go → handler → service → repository` 走一遍，每层只问一句话：

- handler 有没有混进业务规则？
- service 有没有依赖 HTTP/框架类型？
- repository 有没有做业务判断？
- 每层有没有一个空的、不必要的抽象？

发现问题就改，别留到后面。

---

## 5. 今天的检查清单

- [ ] Ctrl+C 后服务等几秒再退出，正在处理的请求能完成
- [ ] 收到 SIGTERM 行为相同
- [ ] 写出 defer 三问的三个例子并验证
- [ ] pprof 能打开，抓到一次 goroutine profile
- [ ] 全链路走查一遍，记下发现

---

## 6. 今天要记住的问答

1. **优雅关闭的完整流程？** 监听信号 → 停止接收新连接 → 等现有请求完成（有限时）→ 清理资源 → 退出。
2. **`srv.Shutdown` 和 `os.Exit`？** 前者优雅、可等待；后者立即终止。
3. **defer 顺序与参数求值？** LIFO，参数在 defer 语句时求值。
4. **defer 如何改返回值？** 在 return 赋值后、返回前执行，可以修改具名返回值。
5. **goroutine 泄漏怎么发现？** pprof goroutine；看数量随时间只增不减。

---

## 7. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
