# Day4 操作手册 · 并发下的访问计数

> 目标：每次跳转给访问量 +1，并且在并发请求下不出错。
> 今天第一次引入 goroutine 和锁——**先故意写出 panic，再修好**。这是整个项目里最重要的「踩坑日」。

---

## 0. 开始前先回答三个问题

1. **为什么会有并发？** HTTP 服务每个请求一个 goroutine，多个请求同时进来就是并发。
2. **现在哪里不安全？** 内存 map 和 `seq++` 都没有保护，并发读写会直接触发运行时错误或丢数据。
3. **计数放哪？** 今天的实现是在 repository 里存 `visits` 字段，`Resolve` 之后 +1。

---

## 1. 先踩坑：并发读写 map

### 这一句在说什么

「计数先用普通 map，起 10 个并发请求压一下，观察结果」= 写一个小的压测入口（测试或临时 main），同时起多个 goroutine 调同一个 repository 方法。

### 为什么 Go 会直接 panic

`runtime` 检测到 map 并发写会直接 `fatal error: concurrent map writes`，**无法 recover**（这是有意的：数据已经损坏，继续跑没意义）。

### 动手（可以先写一个 `go test` 形式的压测）

```go
func TestConcurrentMap(t *testing.T) {
	m := map[string]int{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				m["k"]++ // 这里会出错
			}
		}()
	}
	wg.Wait()
}
```

跑 `go test -race ./...`，你会看到 `WARNING: DATA RACE` 或 panic。

### 记录

- 现象：______
- 原因：______
- 解决：______

---

## 2. 两个并发原语：goroutine 与 `sync.WaitGroup`

### goroutine 是什么

`go f()` 启动一个**协程**执行 `f`，不会阻塞当前函数。它比线程轻很多（初始栈几 KB，可动态增长），在 Go 里是并发的默认单位。

### 为什么要 `WaitGroup`

`go` 启动后主函数可能立刻结束，程序退出，协程还没跑完就没了。`WaitGroup` 让主协程等它们：

```go
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
	wg.Add(1)         // 必须在启动 goroutine 之前
	go func() {
		defer wg.Done() // 结束时减 1
		work()
	}()
}
wg.Wait()             // 等到计数归零
```

### 三件套的顺序

> `Add` 必须在 `go` 之前，`Done` 必须在 goroutine 内用 `defer`，`Wait` 在启动后。

如果 `Add` 写在 goroutine 里，可能出现 `Wait` 已经返回而 `Add` 还没执行 → 逻辑错乱甚至 panic（`negative WaitGroup counter`）。

### 你要能回答的

- [ ] goroutine 和 OS 线程的区别？为什么 goroutine 更轻？
- [ ] `WaitGroup.Add` 为什么要放在 `go` 之前？

---

## 3. 用 `sync.Mutex` 修复计数

### 这一句在说什么

「用 `sync.RWMutex` 修复」= 给 map 加上锁，读和写都先锁住。

```go
type memRepository struct {
	mu    sync.RWMutex
	store map[string]*model.ShortURL
}

func (r *memRepository) IncrVisit(ctx context.Context, code string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[code].Visits++
}
```

### 为什么用 `defer Unlock`

即使函数后续加了 `return`，锁也会释放。**忘记解锁是死锁的经典来源**。

### RWMutex 什么时候用

- 读多写少的场景（跳转读、计数写）→ `RLock` 可以多个读者并行。
- **写和读互斥**：有 `Lock` 持有时，`RLock` 也会等。
- 不可重入：同一个 goroutine 已经 `Lock` 再 `Lock` 会死锁（Go 的锁不是可重入的）。

### 你要能回答的

- [ ] Mutex 和 RWMutex 的区别？什么时候 RWMutex 反而更慢？（读少写多、锁竞争激烈）
- [ ] 什么是「锁的粒度」？锁整个 map 和锁单个 key 的取舍？

---

## 4. 闭包捕获循环变量的坑

### 这一句在说什么

「故意用 `for i := 0; i < 10; i++ { go func(){ use(i) }() }` 踩坑」——

在 Go 1.22 之前，循环变量 `i` 是**整个循环共用同一个变量**，所有 goroutine 读到的可能是循环结束时的值（全是 10）。从 Go 1.22 起每个迭代有新的 `i`，**但要看 `go.mod` 里的 `go` 版本**：模块版本决定语义。

### 怎么修

```go
for i := 0; i < 10; i++ {
	i := i // 旧式写法：在循环体内声明一个新的 i
	go func() { use(i) }()
}
```

或者直接传参：`go func(n int) { use(n) }(i)`。

### 你要能回答的

- [ ] 为什么旧版本的循环变量会共享？`go.mod` 版本怎么影响这个行为？
- [ ] 闭包捕获的是「变量」还是「值」？

---

## 5. 用 `-race` 检查数据竞争

### 这一句在说什么

「跑 `go test -race`」= 用竞争检测器编译并运行，发现互相矛盾的读写。

### 为什么重要

数据竞争在 Go 里是**未定义行为**，不一定会 panic，可能只是偶尔算错。`-race` 是发现它的标准手段。

### 动手

- 在修好（加了锁）之后跑 `go test -race ./...`，应该通过。
- 把锁去掉再跑一次，看它报哪一行。

### 你要能回答的

- [ ] `-race` 是怎么发现问题的？（检测同一内存的无同步读写，不是靠猜）
- [ ] 有锁了就一定没有竞争了吗？（No：锁的范围、锁的对象都可能错）

---

## 6. 并发安全计数最终实现与验证

### 目标行为

- 并发 100 次 `IncrVisit`，最终 `Visits == 100`。
- 并发跳转时不会 panic。

### 还需要注意什么

- `Resolve` 读取 `visits` 和 `IncrVisit` 写 `visits` 是不同方法，**读也要加锁**，否则会读到一半。
- 今天不用原子变量（`atomic`），Day10 才讲。先用锁，把语义搞清楚。

### 你要能回答的

- [ ] 为什么「读」也需要保护？（写可能正在修改同一个字段）
- [ ] 「加锁的 map」和「并发安全的 map」有什么区别？（`sync.Map` 是另一种选择，Day5 讲）

---

## 7. 今天的检查清单

- [ ] 复现了一次 `concurrent map writes` 或 `DATA RACE`
- [ ] 加了锁之后 `go test -race` 通过
- [ ] 并发 100 次计数结果是 100
- [ ] 故意踩过循环变量闭包坑，并写出两种修法
- [ ] 你能讲清 goroutine / WaitGroup / Mutex 各自解决什么问题

---

## 8. 今天要记住的问答

1. **goroutine 泄漏是什么？** 启动了 goroutine 但永远阻塞（channel 没人收、WaitGroup 没 Done），不会退出。今天开始留意，Day7/Day11 有排查手段。
2. **WaitGroup 的典型误用？** `Add` 在 goroutine 内、copy 了 WaitGroup、忘记 `Done`。
3. **Mutex 能重入吗？** 不能；同一 goroutine 重复 Lock 会死锁。
4. **`-race` 的代价？** 性能变慢，属于测试时用的。

---

## 9. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
