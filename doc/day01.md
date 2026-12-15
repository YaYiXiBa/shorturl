# Day1 操作手册 · 搭起第一个接口：创建短链（内存版）

> 目标：用标准库起一个能跑的 HTTP 服务，实现 `POST /api/shorten`，把「长链接 → 短码」先存在内存里。
> 今天不接数据库、不上框架，重点是把 Go 一个可运行服务的最小骨架摸清楚。

---

## 0. 开始前先回答三个问题

1. **这个接口是给谁用的？** 前端/用户把长链接发过来，我们返回一个短码，比如 `abc123`。
2. **数据存在哪？** 今天先存在内存里（一个 `map`），程序一重启就没了——这是故意的，后面 Day8 才换成 MySQL。
3. **短码怎么来？** `GET /abc123` 时靠 code 反查原链接，所以内存里必须有 `code → 原链接` 的映射。

> 这三个问题想清楚，就知道今天每个文件为什么存在，而不是照着敲。

---

## 1. 建目录骨架

### 为什么不能把所有代码都放在 `main.go`

刚开始一个 `main.go` 确实能跑，但接口一多就乱了：
- handler（处理 HTTP）和业务逻辑混在一起，没法单独测试；
- 换存储（内存 → MySQL）会改动所有代码。

所以先用最少的目录把「入口 / 业务 / 数据」分开。**今天只用到 2 个包，但目录先立好。**

### 要建成的样子

```
shorturl/
├── go.mod
├── cmd/
│   └── api/
│       └── main.go          # 程序入口，只做装配和启动
├── internal/
│   ├── handler/
│   │   └── handler.go       # HTTP 层：解析请求、调用 service、写响应
│   ├── service/
│   │   └── service.go       # 业务层：创建短链、查短链
│   ├── repository/
│   │   └── repository.go    # 数据层：内存 map（Day8 换 MySQL）
│   └── model/
│       └── shorturl.go      # 数据结构
└── configs/
    └── config.go            # 配置（已有，Day9 才真正用）
```

### 每个目录的名字是什么意思

| 目录 | 名字来源 | 这层要做什么 | 不该放什么 |
|---|---|---|---|
| `cmd/api/` | `cmd` = 命令；`api` = 这个二进制 | 读配置、组装依赖、启动 HTTP 服务 | 业务逻辑、SQL |
| `internal/` | Go 的约定：这个目录下的包**只能被本项目 import** | 装项目内部代码 | 给别人用的工具 |
| `internal/handler` | handler = 处理器 | 把 HTTP 请求变成 service 调用 | 数据库访问 |
| `internal/service` | service = 业务服务 | 业务规则（判重、生成短码） | HTTP 细节（不碰 `http.ResponseWriter`） |
| `internal/repository` | repository = 仓库/数据访问 | 存取数据 | 业务规则 |
| `internal/model` | model = 数据模型 | 结构体定义 | 方法里的大量逻辑 |

> 为什么用 `internal`？Go 有个硬规则：**`internal` 目录下的包，只有同一模块的代码能 import**，外部项目 import 不到。这样你的内部实现不会被别人依赖，改起来没有心理负担。你现在的 `internal/service` 已经用了这个规则。

### 命令与验证

在项目根目录：

```bash
go mod init shorturl        # 已做过：生成了 go.mod，module 名就是 shorturl
go run ./cmd/api            # 编译并运行 cmd/api 下的 main
```

**验证你自己做对没有**：`go run ./cmd/api` 能运行起来，不报错（现在 `cmd/api` 还没建，先建目录和空 `main.go`，里面有 `func main() {}` 即可）。

**Windows 上双击 exe 一闪而过不是程序坏了**：`go build -o api.exe ./cmd/api` 出来的 exe 如果 `main()` 跑完就结束，控制台窗口会先打印再关闭。HTTP 服务本该一直运行，所以敲完 `main()` 应当阻塞在 `ListenAndServe`（Day1 后面会写）；在那之前，验证要这样跑：

```powershell
# 在项目根目录打开 PowerShell 或 cmd，先 cd 到项目目录
cd D:\dev\projects\shorturl
go run ./cmd/api
# 或者先 build 再在前台运行（终端会一直被占住）：
go build -o api.exe ./cmd/api
.\api.exe
```

测接口要用**另一个**终端 `curl`。不要双击 exe：服务进程要占住终端，而不是启动完就退出。

<details>
<summary>还没建 cmd/api 时怎么办</summary>

先在 `cmd/api` 下建一个空的 `main.go`：

```go
package main

func main() {}
```

然后 `go run ./cmd/api` 应该没有任何输出、正常退出。`go run` 后跟的是**包的导入路径**。`./cmd/api` 表示「当前目录下的 cmd/api 这个包」。
</details>

> 现在项目里已有一个 `cmd/main.go`（顶层 main 包）。`cmd/api/main.go` 和它是两个不同的包，`go run ./cmd/api` 只运行 api 这一个。要不要保留顶层 `main.go` 由你决定，建议删掉或挪进 `cmd/`。

---

## 2. 定义 `model.ShortURL`

### 这一句到底在说什么

「定义 `model.ShortURL` 结构体 + JSON tag」拆成四件事：

1. **`model`** 是包名（`internal/model/shorturl.go` 里 `package model`）。
2. **`ShortURL`** 是类型名，大写开头 = 包外可见（exported）。包内调用的写法是 `model.ShortURL`。
3. **结构体** 是 Go 的「记录类型」，很多字段打包成一个类型，类似 Java 的 POJO。
4. **JSON tag** 是结构体字段上的反引号注解，告诉编码器：这个字段在 JSON 里叫什么名字。

### 为什么需要它

接口入参和出参都是 JSON。Go 要把请求里的 JSON 变成结构体、把结构体变回 JSON，这个结构体就是 **model**。现在先手工用 `json.Unmarshal`/`Marshal`，跨不过这一步。

### 动手：先想再写

1. 「创建短链」的**请求**需要什么字段？→ 只有 `url`（长链接）。
2. 「创建短链」的**响应**需要什么字段？→ `code`（短码）。
3. 内存里要存的记录有哪些字段？→ `code`、`url`、创建时间。

先别抄代码，自己写出这三个结构体，再用下面的名字对照：

- 请求/响应可以叫 `CreateRequest` / `CreateResponse`（放 handler 包或 model 包都行）
- 存储记录就是 `ShortURL`

```go
package model

import "time"

type ShortURL struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}
```

### JSON tag 长什么样

```
`json:"code"`
```

- 反引号 `` ` `` 包起来的是 **struct tag**（结构体标签），是给运行时（反射）读的注解。
- `json:"code"` 意思是：序列化时字段名用 `code`。
- **不同名字的字面量大小写**：Go 字段名 `Code`（大写），JSON 里通常是小写 `code`，所以需要 tag。
- **如果没有 tag 会怎样？** 字段名 `Code` 会被原样输出成 `"Code"`。如果是随便定的名字，前端就得对大小写敏感。
- 常用扩展：`json:"name,omitempty"`（零值不输出）、`json:"-"`（永远忽略）、`json:"age,string"`（数字也编码成字符串）。

### 你要能回答的

- [ ] 为什么结构体字段名大写、JSON 字段名小写？
- [ ] 结构体没有 tag 时，序列化结果是什么？
- [ ] `omitempty` 对哪些值生效？（答案：零值，如 `""`、`0`、`nil`）

### 自查

```bash
go build ./...
```

能编译通过即可。两个含同样字段名的结构体在同一个包里会冲突，注意名字别重。

---

## 3. 用 `net/http` 写 `POST /api/shorten`

### 这一句在说什么

「用 `net/http` 写接口」= 不借助 Gin 这些框架，直接用标准库的 `http.HandleFunc` 注册路由，自己解析 JSON、自己返回 JSON。

### 为什么要先写标准库版本

因为 Day6 会换 Gin。如果不先写过一遍，你只会知道 `r.POST("/api/shorten", handler)` 能工作，不知道框架替你做了什么（路由匹配、JSON 绑定、响应封装）。也就是说：**先用难的方式写一遍，才知道框架省了什么**。

### `GET` 和 `POST` 的区别在这里

- 今天只做 **POST**：前端把 `{"url": "https://..."}` 放到请求体里发过来 → 我们生成短码 → 返回 `{"code":"abc123"}`。
- **GET `/{code}` 是 Day3 的事**，从缓存里找出原链接返回 302 跳转。

### 动手顺序（先想再写）

1. **先定路由**：`mux.HandleFunc("/api/shorten", ...)` —— 标准库 `http.ServeMux` 支持按路径注册 handler。
2. **handler 拿到请求后要做的四件事**（想一想顺序）：
   - 限制请求体大小（`http.MaxBytesReader`），防止别人塞超大内容；
   - 把 body 里的 JSON 解到你的结构体（`json.NewDecoder(r.Body).Decode(&req)`）；
   - 调 service 拿到 code；
   - 把结果编码成 JSON 写回去，顺便设置 `Content-Type: application/json`。
3. **错误分支**：Json 解不出来 / url 为空 / url 不合法 → 返回 400 和一条 JSON 错误信息，**不要直接 `http.Error` 给纯文本**，保持一致。

### 一个对照实现（不要直接抄，先自己写）

```go
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 请求体最多 1MB

	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	code, err := h.svc.CreateShortURL(r.Context(), req.URL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, CreateResponse{Code: code})
}
```

### 三个你会踩的点

- `r.Body` 被读一次就没了，别反复 `Decode`。
- 写完响应后 **不要再写第二遍**，会出现 `http: superfluous response.WriteHeader call` 警告。
- Go 没有异常，错误得自己判断；这里的 `err` 不能忽略。

### 为什么 handler 里不直接写 business 逻辑

handler 的职责只有一个：把 HTTP 请求变成对各层函数的调用。业务规则（生成短码、判重）放 service，数据存取放 repository。这样 service 能脱离 HTTP 单元测试。

### 验证

```bash
go run ./cmd/api

# 另一个终端
curl -X POST http://localhost:8080/api/shorten -H "Content-Type: application/json" -d "{\"url\":\"https://example.com\"}"
```

- 应返回 `{"code":"..."}`；
- 再发一次同样的请求，观察 code 是否相同（相同 = **幂等**，这是 Day2 要正式处理的问题）。

---

## 4. 内存存储：先用 `map`

### 为什么用 map

短码是唯一 key，查询要快（O(1)），一个 `map[string]*ShortURL` 最直接：

```go
type memRepository struct {
	store map[string]*model.ShortURL
}
```

### 今天先不加锁

**故意**的。你现在不会遇到并发问题（还没并发），但 Day4 会故意压出 `concurrent map writes` panic 让你看现象。今天的任务是「先跑通」，不是「先加锁」。

### 内存中的服务重启就没了

这是预期行为。要验证：`Ctrl+C` 停掉再启动，数据就没了。把这件事记在今天踩坑里，Day8 接 MySQL 时对照。

### 内存 Repository 的最小方法

```go
type Repository interface {
	Save(ctx context.Context, url *model.ShortURL) error
	GetByCode(ctx context.Context, code string) (*model.ShortURL, error)
}
```

- 接口的方法用 `ctx` 传下去（Day7 才真正用上，但今天就可以带上，后面不用改签名）。
- **保存时要查重**：同样的 url 已经存在就返回原来的 code（否则同一个 URL 会生成一堆短码，前端每个请求都在创建新的）。

### 怎么生成 code

今天为了不依赖转换函数，先随便用一个**递增数字转十进制字符串**：

```go
var seq uint64
func nextCode() string { seq++; return strconv.FormatUint(seq, 10) }
```

Day3 会换成 base62 编码（更短）。**今天先用最简单的，保证流程跑通。**

### 验证

- `curl` 两次同样的 url，两次返回同一个 code；
- 重启服务后同一个 url 再发一次会返回新 code（因为内存丢了）——记下这个现象。

---

## 5. 在 `main.go` 里装配并启动

### 为什么需要「装配」

Go 没有 Spring 的 IOC：**谁来 new 出 repository、谁把它传进 service、谁把 service 传进 handler，全靠你自己写**。这部分就是你的 `main.go`：

```go
func main() {
	repo := repository.NewMemory()          // 建数据层
	svc := service.NewService(repo)         // 建业务层，注入数据层
	h := handler.New(svc)                   // 建 handler，注入业务层

	mux := http.NewServeMux()
	mux.HandleFunc("/api/shorten", h.Shorten)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // 防止慢请求攻击
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
```

### 三个细节

- `http.ErrServerClosed`：正常关闭时 `ListenAndServe` 会返回这个错误，不是真正的错误。
- `srv.Shutdown(ctx)` 出现在 Day11，今天用 `ListenAndServe` 就行。
- `Addr` 先用 `:8080` 常量，Day9 才搬进配置文件（现在别引入 viper）。

### 验证

`go run ./cmd/api` 后，浏览器访问 `http://localhost:8080/api/shorten` 会 405/空响应，这是预期的（浏览器发 GET，你只注册了 POST）。用 curl 发 POST 才成功。

---

## 6. 今天的检查清单

- [ ] `go run ./cmd/api` 能启动，监听 8080
- [ ] `POST /api/shorten` 返回 `{"code": "..."}`
- [ ] 重复提交同一 URL 返回同一个 code（幂等）
- [ ] 空 body / 非法 JSON 返回 400 JSON 错误
- [ ] 重启后内存数据丢失（观察并记录）
- [ ] 你能说清：`internal` 不可被外部 import；`model` 包和 `ShortURL` 字段大小写的含义；tag 的作用；本地没加锁是故意的

---

## 7. 今天要记住的问答

1. **为什么目录要分成 handler / service / repository？** 每层职责单一：handler 管 HTTP，service 管业务，repository 管数据。好处：换存储不改业务，业务能脱离 HTTP 测试。
2. **为什么用 `internal`？** 编译期强制：只有同模块代码能 import，防止外部依赖你的内部实现。
3. **JSON tag 是什么？** 结构体字段上的元信息，运行时通过反射读取；`json:"code"` 指定序列化时的字段名。
4. **`http.ServeMux` 怎么匹配？** 这里只有 `"/api/shorten"` 这个精确路径；之后 `/{code}` 这种变量路径是 Day6 的 Gin radix 树的重点。
5. **为什么先写标准库不直接上 Gin？** 先理解框架替你做了什么，才谈得上选型和排障。

---

## 8. 收尾：写你的踩坑记录

在当天笔记里补三条：
- 现象：
- 原因：
- 解决/怎么讲：

> 只记你**真实遇到**的，别抄示例。
