# Day10 操作手册 · 测试与并发安全收尾

> 目标：给核心逻辑写测试，用 `-race` 和 benchmark 验证并发安全与性能，并把短码生成改成原子自增。
> 今天把分散的知识点（测试、atomic、sync.Once、sync.Pool）收拢。

---

## 0. 开始前先回答三个问题

1. **为什么要写测试？** 短期看是负担，长期是安全网；Go 把测试做成语言级工具（`go test`），一个文件就能跑。
2. **`-race` 和 benchmark 分别解决什么？** `-race` 找并发 bug；benchmark 看性能/分配。
3. **为什么短码生成要改 atomic？** Day3 的自增在并发下会重复/丢号；`atomic.AddUint64` 无锁且安全。

---

## 1. table-driven 单测

### 这一句在说什么

「给 `Encode/Decode`、`ValidateURL` 写 table-driven 单测」= 把多组输入输出放进 slice，循环断言：

```go
func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		in   uint64
		want string
	}{
		{name: "zero", in: 0, want: "0"},
		{name: "one", in: 1, want: "1"},
		{name: "62", in: 62, want: "10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convert.Encode(tt.in); got != tt.want {
				t.Errorf("Encode(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
```

### 要点

- `t.Run(name, ...)` 子测试：失败时能看到是哪个用例。
- **必须覆盖**：零值、边界（最大 uint64）、非法输入。
- `t.Fatalf` 立刻停止；`t.Errorf` 继续跑其他断言。
- 你现有的 `service_test.go` 用 `fmt.Println` 打印而不做断言 —— **这不叫测试**，今天要改成断言。

### 你要能回答的

- [ ] `t.Run` 的好处？
- [ ] 为什么测试要覆盖非法输入和边界？

---

## 2. 运行测试与竞争检测

```bash
go test ./...            # 全部测试
go test -race ./...      # 开启竞争检测
go test -v ./internal/... # 看每个用例输出
```

- `-race` 变慢（约 2-10 倍）但值得；CI 里跑。
- 竞争检测能发现「偶尔才触发」的 bug。

---

## 3. benchmark

```go
func BenchmarkEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = convert.Encode(uint64(i))
	}
}
```

```bash
go test -bench . -benchmem
```

输出 `ns/op`（每次耗时）、`B/op`（每次分配字节）、`allocs/op`（每次分配次数）。**`allocs/op` 是理解内存分配的关键指标。**

### 你要能回答的

- [ ] benchmark 的 `b.N` 是什么？
- [ ] 为什么关心 `allocs/op`？（减少 GC 压力）

---

## 4. atomic：给短码生成加锁

### 这一句在说什么

```go
var seq uint64

func nextCode() string {
	n := atomic.AddUint64(&seq, 1)
	return convert.Encode(n)
}
```

### 为什么用 atomic 而不是 Mutex

- 计数/自增这类**单个变量**的原子操作，`atomic` 是无锁的、更快。
- `Mutex` 适合一组相关数据需要一起更新。
- 面试边界：简单加减用 atomic；复合操作/需要保护多个字段用锁。

### 并发测试

```go
func TestNextCodeUnique(t *testing.T) {
	var wg sync.WaitGroup
	codes := make([]string, 1000)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = nextCode()
		}(i)
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, c := range codes {
		if seen[c] {
			t.Fatalf("duplicate code %s", c)
		}
		seen[c] = true
	}
}
```

### 你要能回答的

- [ ] atomic 和 Mutex 怎么选？
- [ ] 为什么 `atomic.AddUint64` 能保证不重复？

---

## 5. `sync.Once`

### 这一句在说什么

「用一个 `sync.Once` 初始化全局短码生成器（或缓存）」：

```go
var (
	once   sync.Once
	generator *Generator
)

func Get() *Generator {
	once.Do(func() {
		generator = newGenerator()
	})
	return generator
}
```

`Do` 保证函数只执行一次，并发调用也是安全的。典型用途：单例、初始化全局配置/连接池。

### 你要能回答的

- [ ] `sync.Once` 和 `init()` 的区别？（`Once` 懒加载、可传参；`init` 包加载时执行）
- [ ] `once.Do` 里 panic 会怎样？（再次调用会重试）

---

## 6. `sync.Pool`

### 这一句在说什么

「`sync.Pool` 复用对象降低 GC 压力」= 把频繁创建的对象（如 buffer、临时 struct）缓存起来复用：

```go
var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

buf := bufPool.Get().(*bytes.Buffer)
buf.Reset()
// 用完
bufPool.Put(buf)
```

### 注意

- `sync.Pool` 里的对象**可能随时被 GC 回收**，不是持久缓存。
- 适合「对称的频繁创建销毁」（大量临时 buffer）；不适合有状态且必须保留的对象。
- 池中没有对象时调用 `New`。

### 你要能回答的

- [ ] `sync.Pool` 和普通缓存（`sync.Map`）的区别？
- [ ] 为什么 Pool 能降低 GC？（减少分配次数和堆对象数量）

---

## 7. 逃逸分析

### 这一句在说什么

「`go build -gcflags="-m"` 观察逃逸」：

```bash
go build -gcflags="-m" ./internal/...
```

输出里 `escapes to heap` 表示该变量从栈分配到堆。

### 会逃逸的典型情况

- 返回局部变量的指针。
- 被闭包捕获。
- 体积过大（超过栈帧阈值）。
- 传给 interface（装箱）。「`fmt.Println` 参数是 interface{} 会逃逸」——所以热路径里尽量少用泛型/接口传递，或者用 `strings.Builder`。

### 为什么要关心

堆分配要被 GC 回收，成本更高；能栈分配就栈分配。

### 你要能回答的

- [ ] 逃逸分析的规则有哪些？
- [ ] 返回局部变量指针为什么安全？（编译器把它放堆上了）

---

## 8. 今天的检查清单

- [ ] `Encode/Decode/ValidateURL` 有 table-driven 单测，含非法和边界
- [ ] `go test ./... -race` 通过
- [ ] benchmark 能看到 `allocs/op`
- [ ] 短码生成用 `atomic.AddUint64`，并发测试验证不重复
- [ ] 用 `sync.Once` 初始化一个全局对象
- [ ] （可选）找一个逃逸的变量并说明原因

---

## 9. 今天要记住的问答

1. **atomic vs Mutex？** 简单变量用 atomic（无锁），复合操作/多字段用锁。
2. **测试为什么在 Go 里是语言级能力？** `go test` 内建，`*_test.go` 文件约定，`testing` 包提供断言/子测试/基准。
3. **`-race` 是什么？** Go 的竞争检测器。
4. **`sync.Once` 与 `sync.Pool` 的适用场景？** 一次性初始化 vs 对象复用。
5. **逃逸分析的意义？** 决定栈/堆分配，影响 GC 压力。

---

## 10. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
