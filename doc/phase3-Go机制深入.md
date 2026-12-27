# P3 · Go 机制深入

> 目标：在项目代码上理解 Go 特有的 context、并发模型、内存与变量规则，不单独刷题。围绕「访问计数」「超时取消」两个真实场景展开。

## 1. context：超时与取消

- 请求级超时在 handler 用 `context.WithTimeout` 创建，沿 handler → service → repository 传递；下游监听 `ctx.Done()`，DB / HTTP 调用把 ctx 传下去（驱动层会尊重 ctx）。
- `defer cancel()` 必须调用，否则父 context 持有子 context 直到超时，造成泄漏；根 context 用 `context.Background()`，请求 context 从 `r.Context()` 取。
- **取消要贯穿链路**：上游超时返回不等于下游停止；下游无视 ctx，goroutine 会继续挂着。
- `select` 监听 `Done()`；`time.After` 在循环里反复创建 timer 不回收，需要周期触发时用 `NewTicker` / `NewTimer` 并 `Stop()`。
- context 传值边界见 P2：只放请求域小值。

## 2. 并发：访问计数场景

### 模型

- HTTP 服务每个请求一个 goroutine；goroutine 初始栈几 KB、可动态增长，比 OS 线程轻得多，由 Go 运行时调度。

### 同步原语选型

| 场景 | 选择 | 说明 |
|---|---|---|
| 单个变量自增 / 计数 | `sync/atomic` | 无锁，最快 |
| 一组相关数据要一起更新 | `sync.Mutex` | 保护临界区 |
| 读多写少 | `sync.RWMutex` | 读者并行；不可重入，读少写多时反而更慢 |
| 等一组 goroutine 收尾 | `sync.WaitGroup` | `Add` 在 `go` 之前，`Done` 在 goroutine 内 `defer`，`Wait` 收尾 |
| 一次性初始化 | `sync.Once` | 并发调用只执行一次 |
| 读多写少、key 稳定 | `sync.Map` | 对比普通 map + RWMutex |
| 频繁创建销毁的临时对象 | `sync.Pool` | 对象复用；池内对象可能被 GC 回收，不是持久缓存 |

### 数据竞争

- map 并发写会被运行时直接 `fatal error: concurrent map writes`，**不可 recover**（数据已损坏）。
- `go test -race` 检测无同步的读写；加了锁不代表没有竞争——锁的范围、锁的对象错了仍会出问题。

### 常见坑

- **闭包捕获循环变量**：捕获的是变量本身不是值；注意 `go.mod` 里的 go 版本对循环变量语义的影响（1.22+ 每轮新建变量）。
- **channel 关闭**：只由发送方 close；关闭后再发送会 panic。
- **goroutine 泄漏**：往无缓冲 channel 发送但没人接收、`select` 没有退出路径、下游无视 ctx 一直阻塞。

## 3. 内存与变量

### 栈 / 堆与逃逸

- 变量默认栈分配；返回局部变量指针、被闭包捕获、体积过大会逃逸到堆。
- `go build -gcflags="-m"` 查看逃逸；堆分配需要 GC 回收，成本更高，热路径尽量减少逃逸。

### 零值与 nil

- nil map 可读不可写（写入 panic），nil slice 可 append。
- 接口 nil 陷阱：`var p *T = nil; var i any = p; i != nil`（接口值里装了类型信息），判断 nil 要小心。

### slice 与 range

- slice 底层 `ptr / len / cap`，扩容后旧引用失效；共享底层数组时互相影响。
- `range` 遍历是值拷贝，遍历中改元素要用下标 `for i := range s`。

### 接收者

- 值接收者拷贝一份；指针接收者共享原对象。需要修改字段或结构体较大时用指针接收者。
- 类型是否实现接口，由方法集（值 / 指针接收者）决定。

## 验收

- 并发 100 次计数，最终访问量等于 100；`go test -race ./...` 通过。
- 慢操作能在超时后返回；能说出一个 goroutine 泄漏的典型场景和排查入口。
- 能讲清：atomic vs Mutex 选型、逃逸发生的典型情况、值 / 指针接收者区别、context 传值边界。

## 按需查阅

goroutine 调度细节、channel 完整规则、`reflect`、接口底层（延后到二阶段）。
