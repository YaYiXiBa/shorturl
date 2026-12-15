# Go 短链项目：以业务为中心的 12 天复习路线

> **目标**：用一个真实的短链服务把 Go 捡回来。每个知识点都是因为业务需要才被「挂」进来，而不是为了背语法。
>
> **背景**：1 年 Java 开发经验，有 Go 基础但不够熟，以往代码主要依赖 AI 生成。
>
> **主教材**：https://golang.xiniushu.com/guide.html（按需检索章节，不再按目录顺序通读）

## 怎么用这份路线

1. **每个任务先写业务需求**：说清楚这个接口/方法做什么、输入输出是什么。
2. **再想清楚要什么工具**：需要切片？需要并发？需要锁？——这时候再去查对应章节，学完立刻用上。
3. **AI 只做三件事**：讲原理、定位报错、review 思路。**不要让它直接生成整块业务代码**，生成出来的你要能一行行讲明白。
4. **每天收尾写一条踩坑记录**：现象 → 原因 → 解决 → 面试怎么答。这是你唯一需要「背」的素材。
5. 项目不要求上线；目标是「自己踩坑 + 能讲出来」。

## 贯穿始终的 5 个业务场景

所有学习任务都从这 5 个场景里长出来，不单独做语法 Demo。

| # | 场景 | 业务问题 | 会牵引出的知识点 |
|---|---|---|---|
| 1 | **创建短链** `POST /api/shorten` | 长链接 → 唯一短码，存下来 | 结构体/tag、参数校验、JSON、错误处理、幂等性 |
| 2 | **访问跳转** `GET /{code}` | 短码 → 原链接，302 跳转 | 路由、字符串转数字、缓存、并发读 |
| 3 | **访问计数** | 每次跳转 +1，带并发 | goroutine、channel、Mutex、atomic、计数丢失问题 |
| 4 | **统计查询** `GET /api/stats/{code}` | 查某个短链的访问量 | map、slice、排序、context |
| 5 | **系统能力** | 配置化、日志、优雅关闭 | viper、zap、signal、context 取消 |

## 技术栈（按业务需要逐步引入）

| 业务需要 | 工具 | 引入时机 |
|---|---|---|
| HTTP 服务 | 标准库 `net/http` → Gin | 从零手写接口在 Day1；Day6 迁移到 Gin，理解框架替你做了什么 |
| 存储 | 内存 → GORM + MySQL | Day1 内存 + 锁；Day8 迁到 MySQL，对比「内存 map vs 数据库」 |
| 并发 | goroutine / channel / sync / atomic | Day4、Day7、Day10 随业务需要引入 |
| 配置 | viper | Day9 抽配置（端口、连接串、超时） |
| 日志 | zap | Day9 全链路结构化日志 |
| 模块管理 | `go mod` | 每个新依赖都用 `go get` / `go mod tidy`，留意 `go.sum` 与 `// indirect` |

> 依赖安装实践中注意：`go.mod` 里 `// indirect` 是你没直接 import 的传递依赖，别手改；新增依赖用 `go get xxx`，删除后跑 `go mod tidy` 清理。

---

## 每日路线

> 每天结构固定：**业务需求 → 你要实现的东西 → 挂载的知识点（含阅读时机）→ 踩坑/面试沉淀**。
> 标 🧱 的是「卡不住了再查」的知识点，别提前啃。
>
> **每天有具体操作手册**：`doc/dayXX.md`（Day1 已写好，后续按同样格式补），手册里解释「这个东西是什么、为什么要它、怎么开始」，跟着做即可。

### Day1 · 搭起第一个接口：创建短链（内存版）

- 📖 操作手册：[doc/day01.md](doc/day01.md)
- **业务需求**：`POST /api/shorten`，入参 `{"url": "https://..."}`，返回 `{"code": "abc123"}`。
- **要实现**
  1. 建目录骨架（`cmd/api` + `internal/handler|service|repository|model`），`go run ./cmd/api` 能起来
  2. 定义 `model.ShortURL` 结构体 + JSON tag
  3. 用 `net/http` 写这个接口，先用内存 map 存（不加锁）
- **挂载知识点**
  - 变量声明 `var` vs `:=`、零值、结构体 `struct` 与 tag → 定义 `ShortURL` 时用
  - 数组 vs slice、slice 底层 `ptr/len/cap` → 用 slice 存记录时理解「为什么 append 后旧引用变了」
  - map 键值结构 → 短码当 key 做内存存储
  - 包导出规则（首字母大写）、多返回值 → 写 `CreateShortURL` 返回 `(ShortURL, error)`
  - `new(T)` vs `make(T, len)`：`new` 只分配返回指针，`make` 初始化 slice/map/channel
  - 零值可用：nil map 可读不可写（写入 panic），nil slice 可 append
  - 常量与 `iota` 定义短码字母表和状态码枚举
- **踩坑/面试沉淀**：零值、`new` vs `make`、nil map 写入 panic、slice 扩容与共享底层数组、map 并发读写 panic（Day1 先只记下现象）

### Day2 · 输入校验与业务错误

- 📖 操作手册：[doc/day02.md](doc/day02.md)
- **业务需求**：非法 URL（空、不是 http/https、超长）要返回明确的错误码，不能 500。
- **要实现**
  1. 校验函数 `ValidateURL`，返回业务错误
  2. 定义业务错误 `ErrInvalidURL` / `ErrCodeNotFound`，用 `errors.Is` 判断
  3. handler 把业务错误映射成 HTTP 状态码 + JSON 错误体
  4. 用 `errors.Join` 合并多条校验错误（可变参数 `...` 的用法）
- **挂载知识点**
  - `if` 前置短语句 / `switch` → 校验分支
  - `error` 是值不是异常；`%w` 包装；`errors.Is` / `errors.As`（Go 1.13+，教材旧章可能没写）→ 包装错误保留调用链
  - 自定义 error 类型（实现 `Error() string`，可加字段）→ 用 `errors.As` 取出；sentinel error 用 `errors.Is` 比较
  - `fmt.Errorf` 对比 Java 异常栈
  - 可变参数 `func(errs ...error)`，调用方用 `slice...` 展开
  - 幂等：同一 URL 重复提交返回同一短码（需唯一索引）
- **踩坑/面试沉淀**：error vs panic 边界；为什么 Go 不推荐用 panic 做业务错误；`errors.Is` 与 `errors.As` 的区别

### Day3 · 跳转接口与短码生成

- 📖 操作手册：[doc/day03.md](doc/day03.md)
- **业务需求**：`POST` 拿到短码后，`GET /{code}` 能 302 跳回原链接；短码用「自增 ID → base62」生成。
- **要实现**
  1. `pkg/convert`：`Encode(n uint64) string` / `Decode(s string) (uint64, error)`（你已有雏形）
  2. `GET /{code}` handler：查不到返回 404 JSON，查到返回 302
  3. 用自增 ID 生成短码，而不是用 hash 的随机碰撞
- **挂载知识点**
  - 函数、多返回值、命名返回、可变参数 → `Encode/Decode` 带 error
  - 字符串不可变、`byte` / `rune` / `string` 转换开销 → 短码拼接
  - `len(s)` 是字节数不是字符数，遍历非 ASCII 要用 `range` 拿 rune
  - `strconv.ParseUint` 解析失败的处理
  - 短码方案取舍：hash 会碰撞、自增可枚举（安全视角），为什么选 base62 自增
  - 并发下 ID 冲突 → 引出 Day10 的 atomic
- **踩坑/面试沉淀**：base62 为什么比随机串好（可控、可逆、无碰撞）；301 会被浏览器缓存导致无法统计，所以用 302；`len` 与 `utf8.RuneCountInString` 的区别

### Day4 · 并发下的访问计数

- 📖 操作手册：[doc/day04.md](doc/day04.md)
- **业务需求**：每次 302 跳转，访问量 +1。
- **要实现**
  1. 计数先用普通 map，起 10 个并发请求压一下，观察结果（大概率 panic）
  2. 用 `sync.Mutex` / `sync.RWMutex` 修复
  3. 写出并发的压测小脚本或 `go test -race`
  4. 故意用 `for i := 0; i < 10; i++ { go func(){ use(i) }() }` 踩闭包捕获循环变量的坑，再用参数传入修掉
- **挂载知识点**
  - goroutine、channel、无缓冲 vs 有缓冲、关闭规则（只由发送方 close）
  - 闭包：捕获的是变量本身不是值；循环变量在 Go 1.22+ 每轮新建（注意 `go.mod` 里的 `go` 版本）
  - `sync.WaitGroup` 三件套、Mutex / RWMutex 不可重入
  - 为什么 map 并发不安全、`-race` 的作用
  - `select`：`default` 非阻塞、`time.After` 超时、`ctx.Done()` 取消
- **踩坑/面试沉淀**：锁粒度与死锁；RWMutex 适用场景；WaitGroup 误用导致 panic；循环变量闭包捕获

### Day5 · 统计查询接口

- 📖 操作手册：[doc/day05.md](doc/day05.md)
- **业务需求**：`GET /api/stats/{code}` 返回该短链的访问量、创建时间。
- **要实现**
  1. 查询接口，返回 JSON
  2. 给列表加「按访问量排序」（slice + `sort`）
  3. 用 `sync.Map` 做热点短码的本地缓存（可选）
- **挂载知识点**
  - struct 组合替代继承、方法接收者（值 vs 指针）
  - `range` 遍历是值拷贝：遍历中改元素无效，要改得用下标 `for i := range s`
  - 排序与 slice 操作、map 遍历（顺序不保证）
  - 接口与实现：定义 `Repository` 接口（`Create`/`GetByCode`/`IncrVisit`），内存实现 + 后续 DB 实现都满足它
  - 类型断言 `v, ok := x.(T)` 与 `type switch`；类型断言失败会 panic，要带 `ok`
  - `sync.Map` 的适用场景（读多写少、key 稳定），对比普通 map + RWMutex
  - 缓存与 DB 一致性：写 DB 后怎么失效本地缓存
- **踩坑/面试沉淀**：值/指针接收者选型；方法集与接口实现；小接口更利于组合；`range` 拷贝与共享底层数组

### Day6 · 迁移到 Gin + 中间件

- 📖 操作手册：[doc/day06.md](doc/day06.md)
- **业务需求**：接口越来越多，手写路由和 JSON 太重复，换 Gin，并把日志/recover 抽成中间件。
- **要实现**
  1. 把 Day1–5 的接口迁到 Gin，路由 / 参数绑定 / 响应统一
  2. 写 `Logger` 中间件和 `Recover` 中间件
  3. 用 `httptest` 给 handler 写测试（标准库风格，不依赖数据库）
- **挂载知识点**
  - Gin 的 radix 树路由（对比标准库 `ServeMux` 的匹配方式）
  - 洋葱模型中间件、`c.Next()`、`c.Abort()`
  - 中间件本质是 `func(http.Handler) http.Handler` 的函数类型，函数是一等公民
  - 参数绑定与 `binding` 校验；`json` 的 `omitempty`、`-`、`,string` tag
  - `net/http` 的 Server/Handler/ServeMux 流程（迁移前先理解，才能说清框架省了什么）
  - `http.Server` 的超时字段（`ReadTimeout` / `WriteTimeout` / `IdleTimeout`）；`http.Client` 默认无超时
  - `panic` & `recover` 只在 defer 中有效 → Recover 中间件
- **踩坑/面试沉淀**：Gin 为什么快；中间件执行顺序；`c.Next()` 前后代码时序；`httptest` 测 handler

### Day7 · 请求链路：超时、取消与 context

- 📖 操作手册：[doc/day07.md](doc/day07.md)
- **业务需求**：慢查询/慢响应不能拖垮服务，给请求加超时。
- **要实现**
  1. 请求进来时创建 `context.WithTimeout`，一路传递到 repository
  2. 在 repository 里 `select` 监听 `ctx.Done()`，超时提前返回
- **挂载知识点**
  - `Context` 四个方法；`WithCancel/Timeout/Deadline`；`context.Background()` 作为根
  - context 只传取消信号和请求域值，**不塞业务大对象**
  - `select` 行为（nil channel 永久阻塞、已关闭 channel 立即返回、`default` 非阻塞分支）
  - `time`、`fmt` 格式化；`time.After` 在循环里的泄漏问题
  - `defer cancel()` 必须调用，否则 context 泄漏
- **踩坑/面试沉淀**：context 设计目的；取消后下游是否真的停止；goroutine 泄漏的典型场景

### Day8 · 接入 MySQL：GORM

- 📖 操作手册：[doc/day08.md](doc/day08.md)
- **业务需求**：重启后数据不能丢，换持久化存储。
- **要实现**
  1. 本地 Docker 起 MySQL，建 `short_urls` 表（`url` 加唯一索引支持幂等）
  2. 用 GORM 写 DB 版 `Repository`，替换内存实现（接口不变，这是 Day5 抽象的价值）
  3. 访问计数改 SQL 原子自增（`UPDATE ... SET visits = visits + 1`），观察高并发下的行锁竞争
  4. 用 `go get gorm.io/gorm gorm.io/driver/mysql` 引入依赖
- **挂载知识点**
  - model tag 与字段映射、`AutoMigrate` 能力与局限
  - GORM 链式调用本质（每次返回新 `*gorm.DB`）
  - 事务 `Transaction`、钩子、软删除（了解即可）
  - 连接池：`sql.DB` 的 `SetMaxOpenConns` / `SetMaxIdleConns` / `SetConnMaxLifetime`（GORM 底层）
  - `Prepared Statement` 与 SQL 注入；`errors.Is(err, gorm.ErrRecordNotFound)`
  - struct tag 与反射 → `🧱 reflect`：GORM/Gin 靠反射读 tag 做映射
- **踩坑/面试沉淀**：AutoMigrate 为什么不适合生产；GORM 如何拼 SQL；事务边界；计数热点如何分摊

### Day9 · 配置化与结构化日志

- 📖 操作手册：[doc/day09.md](doc/day09.md)
- **业务需求**：端口/DSN/超时不能写死在代码里，日志要方便排查。
- **要实现**
  1. `configs/app.yaml` + viper 读取，支持环境变量覆盖
  2. 全链路日志从 `fmt` 换 zap（带 request id / code / error 字段）
- **挂载知识点**
  - 依赖引入：`go get`、`go mod tidy`、`.gitignore` 忽略本地配置
  - `go mod` 细节：版本选择 MVS、`replace` 本地调试、`vendor`、`go.sum` 校验
  - 工程习惯：`gofmt`、`go vet`、`golangci-lint`
  - 配置结构体 + 校验（缺失项启动即报错）
  - 结构化日志的设计与采样策略；`log/slog` 与 zap 对比
  - 请求 ID 通过 context / header 透传，用于日志串联
- **踩坑/面试沉淀**：配置管理方案；日志级别；为什么不用 `log.Fatal` 处理可恢复错误

### Day10 · 测试与并发安全收尾

- 📖 操作手册：[doc/day10.md](doc/day10.md)
- **业务需求**：短码编解码和校验逻辑必须有测试，防止回归。
- **要实现**
  1. 给 `Encode/Decode`、`ValidateURL` 写 table-driven 单测（必须含非法输入与边界值）
  2. 跑 `go test ./... -race`，再跑 `go test -bench . -benchmem` 看一次短码生成的分配
  3. 短码生成改成 `atomic.AddUint64` 自增，写并发测试验证不重复
  4. 用一个 `sync.Once` 初始化全局短码生成器（或缓存）
- **挂载知识点**
  - `testing` 标准写法；`go test -race` 发现数据竞争；`testing.B` 基准测试
  - `sync/atomic` 与 Mutex 的边界（计数器类用 atomic）
  - `sync.Once`：初始化、单例
  - `sync.Pool` 复用对象降低 GC 压力
  - `run -gcflags="-m"` 观察逃逸（🧱）
- **踩坑/面试沉淀**：atomic vs Mutex；`sync.Once` 与 `sync.Pool` 的适用场景；测试为什么在 Go 里是语言级能力

### Day11 · 优雅关闭与一阶段复盘

- 📖 操作手册：[doc/day11.md](doc/day11.md)
- **业务需求**：发版时不能丢在途请求。
- **要实现**
  1. 监听 `SIGINT`/`SIGTERM`，`srv.Shutdown(ctx)` 等待在途请求
  2. 关闭时把内存里未落库的数据刷一下（如有）
  3. 全链路走查 handler → service → repository，确认每层职责
  4. 接一个 `net/http/pprof` 路由，用 `go tool pprof` 抓一次 goroutine / heap
- **挂载知识点**
  - `os/signal`、`context` 取消在关闭流程里的用法
  - defer 三问：LIFO 顺序、参数在 defer 语句时求值、`defer` 修改具名返回值
  - `defer` 的底层（基于链表 / open-coded defer），为什么 Go 1.14 后变快
  - defer 在 `os.Exit` 时不会执行
  - pprof：goroutine 泄漏、heap 内存、CPU 采样的排查入口
- **踩坑/面试沉淀**：优雅关闭的完整流程；`srv.Shutdown` 和 `os.Exit` 的区别；defer 执行顺序与返回值陷阱

### Day12 · 复盘 + 面试模拟

- 📖 操作手册：[doc/day12.md](doc/day12.md)
- **必做**
  1. 汇总踩坑清单（并发 map、defer 捕获、goroutine 泄漏、nil 接口、context 误用…）——**只写你真实遇到的**
  2. 更新 GitHub README（架构、接口、踩坑、取舍）
  3. 3 分钟口述：背景 → 架构 → 关键技术点 → 踩坑 → 学到什么
- **可选加分（挑 1 个）**
  - 创建短链加事务
  - atomic 实现简易令牌桶限流
  - 本地缓存加 TTL
  - 用泛型写一个通用的分页返回结构 `Page[T]`（类型参数与约束）
- **面试沉淀**：把知识点串成项目故事，准备好被追问并发、Gin、GORM、context；泛型是什么时候/为什么引入

---

## 挂载式学习记录（每天填）

不要用「知识点 checklist」，用「这个知识点是在哪个业务里用到的」记：

```markdown
# DayXX 学习笔记

## 今天的业务需求
（一句话：为哪个接口/方法服务）

## 我做了什么
- 改/新增文件：
- 关键代码（要能讲清每一行）：

## 需要的知识点（按需查的章节）
- 知识点 → 在哪行代码用上 → 教材章节链接

## 踩坑
- 现象：
- 原因：
- 解决：
- 面试怎么讲：
```

## 面试高频清单（按业务场景分组，对照打勾）

### 场景 1：创建短链
- [ ] struct tag 与反射：JSON 序列化/GORM 映射的原理
- [ ] 参数校验与 error 包装（`%w`、`errors.Is`）
- [ ] 自定义 error 类型与 `errors.As`；`errors.Join`
- [ ] 幂等：同一 URL 重复提交怎么处理
- [ ] `new` vs `make`；nil map 写入 panic、nil slice append
- [ ] `iota` 与常量枚举

### 场景 2：访问跳转
- [ ] 字符串不可变、`string` / `[]byte` 转换开销
- [ ] `len` 是字节数、`range` 按 rune 遍历
- [ ] base62 编解码与溢出检查
- [ ] 302 / 301 的区别与缓存影响
- [ ] 短码方案取舍（hash 碰撞 / 自增可枚举）
- [ ] `strconv` 解析失败处理

### 场景 3：访问计数
- [ ] map 并发不安全根因与扩容过程
- [ ] Mutex / RWMutex / atomic 选型
- [ ] goroutine 与 OS 线程差异；channel 关闭规则
- [ ] 闭包捕获循环变量
- [ ] `select`：default 非阻塞、`time.After` 泄漏、`ctx.Done()`
- [ ] `sync.Once` / `sync.Pool` / `sync.Map` 适用场景
- [ ] goroutine 泄漏与排查（pprof）

### 场景 4：统计查询
- [ ] slice 扩容与共享底层数组
- [ ] `range` 是值拷贝、遍历中修改元素无效
- [ ] 值/指针接收者、方法集
- [ ] 小接口与组合（Go 接口 vs Java 接口）
- [ ] 类型断言与 type switch
- [ ] `sync.Map` 读多写少场景
- [ ] 缓存与 DB 一致性

### 场景 5：系统能力
- [ ] context 设计与取消传播（`defer cancel()`）
- [ ] 优雅关闭
- [ ] defer 三问：LIFO、参数求值时机、具名返回值
- [ ] defer 底层（open-coded defer）；`os.Exit` 不执行 defer
- [ ] Gin radix 路由、洋葱中间件、`c.Next()` 时序
- [ ] `http.Server` 超时字段；`http.Client` 默认无超时
- [ ] `io.Reader` / `io.Writer` 与 `io.Copy`
- [ ] GORM 链式调用、事务、钩子
- [ ] `database/sql` 连接池（GORM 底层）
- [ ] Go 无 Spring 时的依赖装配方式
- [ ] 单测、table-driven、`-race`、`httptest`、基准测试、逃逸分析
- [ ] `go mod`：MVS、replace、vendor；`go vet` / `gofmt` / golangci-lint
- [ ] 泛型（类型参数与约束）

> 🧱 **二阶段原理（Day12 之后有余力再看）**：GMP 调度、GC 三色标记与写屏障、eface/iface 与 nil 接口陷阱。
> 这些不阻塞业务，等你能讲清「项目里真正的并发问题」后再展开，顺序见下。
> 另：`io.Reader`/`io.Writer`、`bufio` 和调度器源码级细节不是面试必问，碰到再查。

## 二阶段原理专题（可选，按面试需要挑）

| 专题 | 入口问题 | 对应场景 |
|---|---|---|
| 调度器 GMP | 10 个并发请求时 goroutine 是怎么被调度的？ | 访问计数 |
| 内存与逃逸 | 每次请求都在堆上分配什么？怎么减少？ | 创建短链 |
| GC | 压测时 GC 停顿会影响跳转延迟吗？ | 访问跳转 |
| 接口底层 | `var p *T = nil; var i any = p; i != nil` 为什么？ | Repository 接口设计 |
| 内存对齐 | 结构体字段换顺序，`unsafe.Sizeof` 会变吗？ | 创建短链 |

## 用 Java 经验换分

| 维度 | Java | Go | 面试话术 |
|---|---|---|---|
| 线程模型 | 1:1 OS 线程，线程池 | M:N，GMP 调度，goroutine 轻量 | 万级并发时 Go 无需线程池即可承载 |
| 继承 | 类继承 + 接口 | 无继承，组合 + 接口 | 组合更利于解耦与测试 |
| 接口 | 显式 implements | 隐式鸭子类型 | 小接口 + 隐式实现更易组合 |
| 依赖注入 | Spring IOC 反射装配 | 手动构造 + 传参 | 显式依赖，启动路径清晰 |
| GC | 分代、多种收集器可调 | 无分代、并发三色标记 | Go 靠减少分配而非调参 |
| 异常 | throw / catch | error 返回值 + panic | 错误显式化，调用方必须处理 |
| 资源释放 | try-finally / try-with-resources | defer（LIFO，参数先求值） | defer 写在资源获取后一行，注意具名返回值 |
| 泛型 | 类型擦除 | 类型参数 + 约束（1.18+） | 泛型做通用容器/工具，不要滥用 |
