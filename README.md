# Go 短链项目 21 天复习计划

> **目标**：以「短链服务 Demo」为载体，从基础语法 → 进阶语法 → 标准库 → 底层原理 → 框架与 ORM，把 Go 重新系统过一遍，重建工程化思维，能应付面试。
>
> **背景**：1 年 Java 开发经验，有 Go 基础，以往开发主要依赖 AI 生成代码。
>
> **主教材**：https://golang.xiniushu.com/guide.html
> 目录主线（严格按此顺序推进，不提前跳框架）：
> `语法基础 → 语法进阶 → 标准库 → 原理解析 → 实用依赖 → 实用框架 → 数据操作`
>
> **执行规则**
> 1. 每天顺序：**先读文档对应小节 → 自己写伪代码思路 → 手敲实现 → 卡住再查资料/问 AI**
> 2. 禁止直接让 AI 生成整块业务代码；AI 只用于解释原理、定位报错、review 思路
> 3. 项目不要求上线，目标是「自己踩坑 + 理解原理 + 能讲出来」
> 4. 理论思想（设计模式、算法）、实用技术（中间件 / Docker / Linux / Git）本次不列入主线，有余力再补

---

## 一、项目定位与目录结构

### 需求（MVP，够承载所有复习点）

1. 生成短码：长链接 → 唯一短码（自增 ID 转 62 进制，简单可控）
2. 重定向：访问短码 → 302 跳转原链接
3. 存储：MySQL + GORM；热点数据用 `sync.Map` 做本地缓存
4. 接口：创建短链、查询短链信息、访问计数
5. 工程化：分层目录、配置读取、结构化日志、参数校验、错误处理、优雅关闭、单元测试

### 固定目录结构（全程不变，避免反复重构）

```
shorturl/
├── cmd/api/main.go          # 程序入口：配置加载、依赖装配、启动、优雅关闭
├── internal/
│   ├── handler/             # HTTP 层：参数解析、校验、响应返回
│   ├── service/             # 业务层：业务规则、编排
│   ├── repository/          # 数据层：DB / 缓存访问
│   ├── model/               # 结构体：DB 模型、请求响应 DTO
│   └── config/              # 配置结构体与加载
├── pkg/                     # 可复用工具（短码生成器等）
├── configs/                 # yaml 配置文件
└── test/                    # 单元测试
```

### 技术栈

| 用途 | 选型 | 备注 |
|---|---|---|
| HTTP 服务 | 标准库 net/http → Gin | Day12 先用标准库，Day19 换 Gin |
| ORM | GORM | Day20 接入 |
| 数据库 | MySQL | 本地 Docker 起一个即可 |
| 配置 | viper | Day18 |
| 日志 | zap | Day18 |
| 并发 | sync / atomic / channel | 全程穿插 |

---

## 二、每日笔记模板

每天新建 `notes/dayXX.md`，固定四块内容：

```markdown
# DayXX 学习笔记

## 1. 文档阅读小节
- 链接：https://golang.xiniushu.com/guide.html
- 章节：xxx

## 2. 核心知识点梳理
1.
2.

## 3. 代码实现 & 项目改动
- 新增/修改文件：
- 核心代码片段：

## 4. 踩坑记录
- 现象：
- 原因：
- 解决：

## 5. 面试问题整理
Q：
A：
```

---

## 三、21 天日程

### 阶段一：语言入门 · 语法基础（Day1–Day5）

#### Day1｜环境、变量、常量、基础类型、iota

- **文档章节**：语法基础 → 环境搭建 / 变量 / 常量 / 基础类型
- **学习重点**
  - `var` 声明 vs 短变量 `:=`；Go 的零值机制（对比 Java 默认值）
  - 常量定义、`iota` 自增
  - bool / 整数 / 浮点 / string / byte / rune；字符串不可变
- **项目任务**
  1. 建目录骨架，`go mod init shorturl`
  2. 写一个 main，用常量 + iota 定义服务配置项，打印输出
- **面试沉淀**：Go 零值特性；iota 用法；string 底层结构；string 与 []byte 转换开销

#### Day2｜数组、slice、map

- **文档章节**：语法基础 → 数组 / 切片 / map
- **学习重点**
  - 数组是值类型，长度是类型的一部分
  - slice 底层：`ptr / len / cap`；扩容规则；切片共享底层数组的坑
  - map 底层结构；为什么并发读写会 panic
- **项目任务**
  1. Demo：用 slice 存放批量生成的短码，验证扩容时 cap 变化
  2. Demo：用 map 做内存缓存（先不加锁，故意触发并发 panic，留下踩坑记录）
- **面试沉淀**：slice 扩容机制与内存拷贝；`s[1:3]` 与底层数组的关系；map 并发不安全根因

#### Day3｜流程控制 if / for / switch / goto

- **文档章节**：语法基础 → 流程控制
- **学习重点**
  - Go 没有 while，`for` 承担所有循环形态
  - `if` 支持前置短语句；`switch` 默认 break，`fallthrough` 穿透
- **项目任务**：写校验函数，判断长链接是否合法（判空、协议 http/https、长度上限）
- **面试沉淀**：for range 的坑（range 变量地址复用）；switch fallthrough；goto 的合理使用边界

#### Day4｜函数、多返回值、命名返回、可变参数

- **文档章节**：语法基础 → 函数
- **学习重点**
  - 函数是一等公民；多返回值、命名返回、可变参数
  - 包与导出规则：大写导出、小写包内私有
- **项目任务**：`pkg/convert` 下实现 62 进制编码函数（短码生成雏形），带 error 返回
- **面试沉淀**：多返回值的设计动机；导出规则；可变参数底层是 slice；命名返回与 defer 修改返回值的坑

#### Day5｜结构体、方法、值接收者 vs 指针接收者

- **文档章节**：语法基础 → struct / method
- **学习重点**
  - 结构体、匿名字段组合（Go 用组合替代 Java 继承）
  - 值接收者 / 指针接收者：拷贝成本与「能否修改原对象」
- **项目任务**：定义 `model.ShortURL` 结构体，写两种接收者的方法做对比实验
- **面试沉淀**：为什么 Go 没有继承；值/指针接收者选型；大结构体传值性能问题；方法集与接口实现的关系

---

### 阶段二：语言入门 · 语法进阶（Day6–Day10）

#### Day6｜接口、鸭子类型、类型断言、type switch

- **文档章节**：语法进阶 → interface
- **学习重点**
  - 隐式实现，无需 `implements`；鸭子类型
  - 空接口 `any`；类型断言；`type switch`
- **项目任务**：定义 `Repository` 接口（`Create` / `GetByCode` / `IncrVisit`），写一个内存实现先跑通
- **面试沉淀**：Go 接口与 Java 接口的本质差异；类型断言失败会 panic，用 `v, ok :=`；为什么小接口更利于组合

#### Day7｜error、defer、panic & recover

- **文档章节**：语法进阶 → 错误处理 / defer
- **学习重点**
  - `error` 是值，不是异常；`errors.Is` / `errors.As` / `%w` 包装
  - `defer` 后进先出；`defer` 中修改命名返回值会失效
  - `panic` 是运行时致命错误，`recover` 只在 defer 中有效
- **项目任务**：定义业务错误（短码不存在、链接非法）；写全局 recover 中间件雏形
- **面试沉淀**：error 与 panic 的适用边界；defer 执行时机与返回值陷阱；recover 为什么必须在 defer 内

#### Day8｜goroutine 与 channel

- **文档章节**：语法进阶 → goroutine / channel
- **学习重点**
  - `go` 启动协程；无缓冲 vs 有缓冲 channel
  - 发送/接收/关闭规则：**只能由发送方 close**，向已关闭 channel 发送会 panic
  - CSP 通信模型：用通信共享内存，而不是共享内存通信
- **项目任务**：并发批量生成短码 Demo，观察无缓冲 channel 的同步阻塞行为
- **面试沉淀**：goroutine 与 OS 线程区别；channel 底层是环形队列 + 等待队列；死锁的典型场景

#### Day9｜sync 基础：WaitGroup、Mutex、RWMutex

- **文档章节**：语法进阶 → sync 同步原语
- **学习重点**
  - `WaitGroup` 三件套；不要在 goroutine 内部 `Add`
  - `Mutex` 互斥；`RWMutex` 读多写少；不可重入
- **项目任务**：修复 Day2 的 map 并发 panic（Mutex 保护）；并发生成短码加锁压测
- **面试沉淀**：Mutex 与 RWMutex 选型；WaitGroup 误用导致 panic；锁粒度与死锁预防

#### Day10｜反射 reflect

- **文档章节**：语法进阶 → reflect
- **学习重点**
  - `reflect.Type` / `reflect.Value`；读取 struct tag
  - 反射的性能损耗来源（类型检查、动态派发、无法内联）
- **项目任务**：反射读取 `ShortURL` 的 tag，输出 json/db 字段名映射；理解 Gin 绑定、GORM 解析的底层
- **面试沉淀**：反射的优缺点；何时避免反射；struct tag 的读取路径

---

### 阶段三：语言入门 · 标准库（Day11–Day13）

#### Day11｜context / time / fmt / errors

- **文档章节**：标准库 → context 等
- **学习重点**
  - `Context` 接口四方法；`WithCancel` / `WithTimeout` / `WithDeadline`
  - context 用于传递请求域的值与取消信号，**不放业务大对象**
- **项目任务**：给短码查询链路加超时控制，验证超时后 goroutine 是否退出
- **面试沉淀**：context 的设计目的；为什么不能存业务参数；超时后下游是否真的停止

#### Day12｜net/http 与 encoding/json

- **文档章节**：标准库 → net/http / json
- **学习重点**
  - 标准库 Server / Handler / ServeMux 的执行流程
  - `json.Marshal` / `Unmarshal`；`omitempty`、`-`、`string` tag
- **项目任务**：不用 Gin，用原生 net/http 写两个接口：`POST /api/shorten`、`GET /{code}`
- **面试沉淀**：net/http 的连接处理模型；json 序列化的空值与零值区别；为什么大项目仍会选框架

#### Day13｜sync/atomic 与 testing

- **文档章节**：标准库 → atomic / testing
- **学习重点**
  - 原子操作是 CPU 指令级，无锁，适用于计数器类场景
  - table-driven 测试写法（Go 标准实践）
- **项目任务**：短码生成器改用 `atomic.AddUint64` 取自增 ID；给生成函数写 table-driven 单测
- **面试沉淀**：atomic 与 Mutex 的适用边界；`go test -race` 的作用；单测为何在 Go 里如此重要

---

### 阶段四：语言进阶 · 原理解析（Day14–Day17）

#### Day14｜内存模型与逃逸分析

- **文档章节**：原理解析 → 内存 / 逃逸分析
- **学习重点**
  - 栈与堆的分工；goroutine 初始栈小、按需增长
  - 逃逸分析：返回局部变量指针、被闭包捕获、体积过大、interface 装箱等易逃逸
  - 命令：`go build -gcflags="-m"` 观察逃逸结论
- **项目任务**：对项目内 3–5 个函数跑逃逸分析，记录哪些变量上了堆，尝试优化 1 处
- **面试沉淀**：逃逸判定规则；栈分配的优势；对比 Java 的堆分配与 JIT 逃逸分析

#### Day15｜GMP 调度模型

- **文档章节**：原理解析 → 调度器
- **学习重点**
  - G（goroutine）/ M（OS 线程）/ P（逻辑处理器）职责
  - M:N 调度；本地队列 + 全局队列 + 工作窃取
  - 抢占式调度（基于 sysmon 的协作式抢占检测）；syscall 阻塞时 P 的解绑与 handoff
  - `GOMAXPROCS` 的含义
- **项目任务**：手绘 GMP 调度流程图（含窃取、阻塞、唤醒三条路径），整理成笔记
- **面试沉淀**：完整调度流程口述；为什么 goroutine 比线程轻；P 数量与 CPU 的关系；阻塞 syscall 时 P 去哪了

#### Day16｜GC：三色标记、写屏障、STW

- **文档章节**：原理解析 → 垃圾回收
- **学习重点**
  - 三色标记（白/灰/黑）；并发标记中的对象丢失问题
  - 插入写屏障 + 删除写屏障；混合写屏障
  - 两次 STW（开始标记、标记终止）；GC 触发条件（堆增长比例、手动 `runtime.GC`）
  - Go GC 无分代、并发标记清除；对比 Java G1 / CMS
- **项目任务**：做一张对比表：Go GC vs Java G1（分代、停顿、回收算法、调参手段）
- **面试沉淀**：为什么需要写屏障；STW 发生在哪两个点；如何降低 GC 压力（对象复用、减少分配、sync.Pool）

#### Day17｜interface 底层：eface 与 iface

- **文档章节**：原理解析 → 接口底层
- **学习重点**
  - `eface`（空接口：`_type` + `data`）与 `iface`（非空接口：`itab` + `data`）
  - `itab` 缓存与接口方法调用开销
  - 经典坑：`var p *T = nil; var i interface{} = p; i != nil`
- **项目任务**：手写 Demo 复现 nil 接口坑，并写出正确判空方式
- **面试沉淀**：nil 接口陷阱原题与原理；eface 与 iface 结构差异；接口调用为什么比直接调用慢

---

### 阶段五：语言进阶 · 依赖 / 框架 / 数据操作（Day18–Day20）

#### Day18｜实用依赖：viper 与 zap

- **文档章节**：实用依赖 → viper / zap
- **学习重点**
  - viper 读取 yaml、环境变量覆盖、多环境配置
  - zap 结构化日志、字段化输出、日志级别、性能优势
- **项目任务**：抽出端口 / MySQL 连接 / 超时到 `configs/app.yaml`；全链路日志从 fmt 换 zap
- **面试沉淀**：结构化日志的价值；配置管理方案；日志级别与采样策略

#### Day19｜实用框架：Gin

- **文档章节**：实用框架 → Gin
- **学习重点**
  - radix 树（前缀树）路由匹配；为什么比反射式路由快
  - 洋葱模型中间件；`c.Next()` 的调用链；`c.Abort()` 的作用
  - 参数绑定与 `binding` 校验
- **项目任务**：把 Day12 的原生接口迁移到 Gin；接入日志中间件 + recover 中间件
- **面试沉淀**：Gin 为什么快；中间件执行顺序与中断；`c.Next()` 前后代码的执行时序

#### Day20｜数据操作：GORM

- **文档章节**：数据操作 → GORM
- **学习重点**
  - model 标签与字段映射；`AutoMigrate` 的能力与局限
  - 链式调用本质：每次返回新的 `*gorm.DB` 会话（条件累积）
  - 事务 `Transaction`；`Session` 复用；回调钩子（BeforeCreate 等）
- **项目任务**：接入 MySQL + GORM，把内存 Repository 替换为 DB 版本；实现建表、查询、访问计数原子自增
- **面试沉淀**：链式调用原理；AutoMigrate 为什么不适合生产；GORM 如何生成 SQL；软删除与钩子

---

### 阶段六：收尾（Day21）

#### Day21｜工程化收尾 + 复盘 + 面试模拟

- **必做**
  1. 优雅关闭：监听 `SIGINT` / `SIGTERM`，`srv.Shutdown(ctx)` 等待在途请求
  2. 全链路走查：handler → service → repository，确认每层职责单一
  3. 汇总踩坑清单（并发 map、defer 捕获、goroutine 泄漏、nil 接口、context 误用…）
  4. 完善 GitHub README
  5. 3 分钟口述练习：项目背景 → 架构分层 → 关键技术点 → 踩坑与解决 → 学到什么
- **可选加分（挑 1–2 个做）**
  - 短链创建加事务
  - 基于 atomic 的简易令牌桶限流
  - 本地缓存加 TTL 清理
- **面试沉淀**：把知识点串成项目故事，准备好被追问并发、GC、GMP、Gin、GORM

---

## 四、README 模板（项目根目录）

```markdown
# shorturl 短链服务

> Go 语言复习项目：从基础语法、并发、框架到 runtime 底层原理，用于巩固 Go 基础与备战面试，不做线上生产使用。

## 技术栈
Gin / GORM / MySQL / zap / viper / sync / atomic

## 架构分层
handler → service → repository

## 功能
1. 长链接生成唯一短码（自增 ID 转 62 进制）
2. 短码 302 重定向
3. 访问计数
4. 配置化、结构化日志、优雅关闭、单元测试

## 复盘重点
1. 基础：slice / map 底层、结构体组合、接口、error、context
2. 并发：goroutine、channel、sync 原语、atomic
3. 底层：逃逸分析、GMP、三色标记 GC、eface / iface
4. 框架：Gin radix 路由与洋葱中间件、GORM 链式调用

## 踩坑总结
- 
- 
```

---

## 五、面试高频清单（全程对照打勾）

### 基础
- [ ] slice 扩容机制、共享底层数组
- [ ] map 并发不安全根因、扩容过程
- [ ] nil 接口陷阱
- [ ] defer 执行顺序与返回值陷阱
- [ ] error 与 panic 的边界
- [ ] 值/指针接收者选型
- [ ] 逃逸分析

### 并发
- [ ] goroutine 与线程的差异、栈增长
- [ ] channel 底层与关闭规则
- [ ] select 行为（nil channel、已关闭 channel）
- [ ] Mutex / RWMutex / sync.Map / sync.Pool 选型
- [ ] atomic 使用场景
- [ ] context 设计
- [ ] goroutine 泄漏与排查

### 底层
- [ ] GMP 调度全流程
- [ ] 抢占式调度实现
- [ ] 三色标记 + 写屏障 + 两次 STW
- [ ] Go GC 与 Java GC 对比
- [ ] eface / iface 结构

### 框架与工程化
- [ ] Gin radix 路由、洋葱中间件
- [ ] GORM 链式调用、钩子、事务
- [ ] Go 依赖注入方案（无 Spring）
- [ ] 优雅关闭实现
- [ ] table-driven 单测与 `-race`

---

## 六、用 Java 经验换分的对比记忆点

| 维度 | Java | Go | 面试话术 |
|---|---|---|---|
| 线程模型 | 1:1 OS 线程，线程池 | M:N，GMP 调度，goroutine 轻量 | 万级并发时 Go 无需线程池即可承载 |
| 继承 | 类继承 + 接口 | 无继承，组合 + 接口 | 组合更利于解耦与测试 |
| 接口 | 显式 implements | 隐式鸭子类型 | 小接口 + 隐式实现更易组合 |
| 依赖注入 | Spring IOC 反射装配 | 手动构造 + 传参 | 显式依赖，启动路径清晰 |
| GC | 分代、多种收集器可调 | 无分代、并发三色标记 | Go 靠减少分配而非调参 |
| 异常 | throw / catch | error 返回值 + panic | 错误显式化，调用方必须处理 |
