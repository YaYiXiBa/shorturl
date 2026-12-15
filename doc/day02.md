# Day2 操作手册 · 输入校验与业务错误

> 目标：让非法输入得到「明确的、可判断的错误」，而不是一句模糊的失败或 500。
> Day1 的接口只验证了「能跑通」，今天补上「输入不对时该怎么办」。

---

## 0. 开始前先回答三个问题

1. **谁来调用这个接口？** 前端 / 第三方调用方。它们会传错东西：空链接、不是 http(s)、超长字符串。
2. **错了要返回什么？** 不是统一 500。调用方需要知道是「你传错了（400）」还是「短码不存在（404）」。
3. **错误在 Go 里怎么表达？** Go 没有异常，错误是**返回值**。所以「同一类错误」要能被统一识别——靠**哨兵错误（sentinel error）** + `errors.Is`。

> 一句话：今天做的是「错误分类」，让上层能按错误类型做决策，而不是拿字符串比较。

---

## 1. 先定义错误，再写校验

### 这一句在说什么

「定义业务错误 `ErrInvalidURL` / `ErrCodeNotFound`」= 在 `service` 包里声明两个包级变量，类型是 `error`：

```go
var (
	ErrInvalidURL  = errors.New("invalid url")
	ErrCodeNotFound = errors.New("code not found")
)
```

### 为什么要先定义错误

调用方（handler）要据此决定 HTTP 状态码：

```
ValidateURL 返回 ErrInvalidURL  → 400
查库发现不存在 → ErrCodeNotFound → 404
其他错误       → 500
```

如果校验函数只返回 `"url is empty"` 这样的字符串，handler 只能靠 `strings.Contains` 判断，非常脆弱。**哨兵错误让「比较」变成 `errors.Is(err, ErrInvalidURL)`。**

### 命名约定

- 变量名以 `Err` 开头，是 Go 的习惯。
- 包级变量，`errors.New` 创建。

### 你要能回答的

- [ ] `errors.New("...")` 返回的是什么类型？能直接和 `error` 比较吗？
- [ ] 为什么用包级变量而不是每次 `errors.New` 一个新的？

---

## 2. `ValidateURL` 怎么写

### 这一句在说什么

「校验函数 `ValidateURL`，返回业务错误」= 一个纯函数，输入一个字符串，输出 `error`（合法返回 `nil`）。

### 动手顺序（先想再写）

1. **列出所有非法情况**：
   - 空字符串
   - 长度超过上限（比如 2048）
   - 协议不是 http/https（用 `url.Parse` 解析后看 `Scheme`）
   - 解析失败
2. **想顺序和短路**：空直接返回，不用再解析。
3. **返回什么**：返回 `ErrInvalidURL`，或者包装后带上下文。

### 对照实现（先自己写，再对照）

```go
import (
	"errors"
	"net/url"
)

const maxURLLength = 2048

func ValidateURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("url is empty: %w", ErrInvalidURL)
	}
	if len(raw) > maxURLLength {
		return fmt.Errorf("url exceeds %d bytes: %w", maxURLLength, ErrInvalidURL)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("scheme %q not allowed: %w", u.Scheme, ErrInvalidURL)
	}
	return nil
}
```

### 三个你会踩的点

- **`len(raw) > maxURLLength` 用的是字节数**，不是字符数。URL 里非 ASCII 字符会占多字节——这不是 bug，但你要知道自己在数什么（Day3 会正式讲 `len` vs `rune`）。
- `url.Parse("://")` 这种奇怪输入不会一定报 error，要靠 `Scheme` 检查兜住。
- `fmt.Errorf("...: %w", ErrInvalidURL)` 里 `%w` 会把原错误**包进去**，`errors.Is(err, ErrInvalidURL)` 才能穿透找到它。

### 你要能回答的

- [ ] `%w` 和 `%v` 的区别？（`%w` 保留错误链；`%v` 只是拼进字符串）
- [ ] handler 不判断错误类型，把所有错误都返回 500，会有什么后果？

---

## 3. 多条校验错误：`errors.Join` 与可变参数

### 为什么要合并

如果 URL 同时问题很多（为空、超长…），一次返回全部原因对调用方更友好。`errors.Join` 把多个 error 合并成一个，且 `errors.Is` 能穿透查找其中任意一个。

### 可变参数在这里出场

```go
func ValidateAll(errs ...error) error {
	return errors.Join(errs...)
}
```

- `func f(errs ...error)` 表示参数个数不定，**在函数里 `errs` 就是一个 `[]error`**。
- 调用时 `ValidateAll(a, b)` 直接传；如果你手里已有 slice，要加 `...` 展开：`ValidateAll(errs...)`。
- 空 `errors.Join()` 返回 `nil`，这点对「没有错误」很自然。

### 动手

把校验拆成几个小函数，各自返回 error，最后 `Join` 成一个。好处的链路：`ValidateURL` 内部也是这种模式。

### 你要能回答的

- [ ] `func f(errs ...error)` 里 `errs` 的零值是什么？不传参时 `len(errs)` 是几？
- [ ] `errors.Join(nil, nil)` 返回什么？

---

## 4. 自定义错误类型与 `errors.As`

### 这一句在说什么

除了哨兵错误，还可以定义一个**带字段的结构体错误类型**：

```go
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
```

### 为什么要它

哨兵错误只能表达「这一类错了」，带不了细节。如果 handler 想返回「哪个字段错了」，就需要自定义错误类型，用 `errors.As` 取出来：

```go
var ve *ValidationError
if errors.As(err, &ve) {
	// 能拿到 ve.Field、ve.Message
}
```

### `errors.Is` vs `errors.As`（面试常问）

| | 用来找什么 | 写法 |
|---|---|---|
| `errors.Is` | 错误链里有没有**某个错误值** | `errors.Is(err, ErrInvalidURL)` |
| `errors.As` | 错误链里有没有**某个类型**，并取出来 | `errors.As(err, &ve)` |

一句话：`Is` 比「值」，`As` 比「类型」。两者都会沿着 `%w` 包装的链往下找。

### 动手

让 `ValidateURL` 在 URL 不合法时返回 `&ValidationError{Field: "url", Message: "..."}`，在 handler 里用 `errors.As` 判断并返回字段信息。**注意：`errors.As` 的第二个参数必须是指针的指针**（`**ValidationError`）。

### 你要能回答的

- [ ] 为什么 `errors.As` 的第二个参数是 `&ve` 而不是 `ve`？
- [ ] 自定义错误类型的 `Error()` 方法为什么要用指针接收者，还能实现 `error` 接口吗？

---

## 5. 处理「短码不存在」与幂等

### 这一句在说什么

- `ErrCodeNotFound` 在「按 code 查不到」时返回，handler 映射成 404。
- **幂等**：同一个 URL 重复提交，应返回同一个短码，不能每次生成新的。

### 为什么幂等重要

调用方重试或重复点击很常见。如果不判重，同一个 url 会生成十个 code，前端每次拿到的都不同，统计也会乱。

### 今天怎么做到

在内存 repository 里建一个 `url → code` 的反向 map（或保存时线性扫一遍）：

```
Save:
  已有 same URL → 返回原有 code
  否则 → 生成新 code，存 code→url 与 url→code
```

Day8 接 MySQL 后会用 `url` 唯一索引 + `INSERT ... ON DUPLICATE KEY` 或「先查再插」，今天先想清楚逻辑。

### 你要能回答的

- [ ] 内存里为什么要维护两张 map（`code→url` 和 `url→code`）？
- [ ] 如果用一张 map + 线性遍历来找 URL，时间复杂度是多少？

---

## 6. handler 把错误映射成 HTTP 状态码

### 这一句在说什么

handler 不在每次校验里硬编码状态码，而是**在一个地方**做统一映射：

```go
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidURL):
		writeJSON(w, 400, ...)
	case errors.Is(err, ErrCodeNotFound):
		writeJSON(w, 404, ...)
	default:
		writeJSON(w, 500, ...)
	}
}
```

### 为什么集中映射

- 每个 handler 都写一遍会重复、会不一致。
- 集中后一处改全局生效，也是后面换 Gin 时的自然过渡。

### 错误响应统一体

前后端约定一个 JSON 形状：

```json
{ "error": "invalid url" }
```

或者带更多信息：

```json
{ "error": { "code": "INVALID_URL", "message": "..." } }
```

今天选哪种都行，但**全项目一致**。

### 你要能回答的

- [ ] 为什么业务错误不该直接返回 500？
- [ ] 为什么不能让 panic 变成「非受控的 500」？（Day6 的 recover 中间件会回答）

---

## 7. 今天的检查清单

- [ ] 空 url / 非 http(s) / 超长 都返回 400 + JSON 错误体
- [ ] 同一 URL 提交两次，返回同一个 code
- [ ] `errors.Is(err, ErrInvalidURL)` 在包装后仍为 true
- [ ] 自定义错误类型能通过 `errors.As` 取出字段
- [ ] 不存在的 code 返回 404（这是 Day3 接跳转接口时才批量触发，今天可先在 service 里单测）
- [ ] 你能说清 `errors.Is` 与 `errors.As` 的区别、`%w` 为什么不能换成 `%v`

---

## 8. 今天要记住的问答

1. **Go 的错误处理模型和 Java 异常有什么不同？** 错误是返回值，调用方显式处理；异常会打断控制流，Go 用 `panic/recover` 只应对真正的程序错误。
2. **`errors.Is` 怎么做比较？** 逐层沿错误链（`Unwrap`）比较，能找到被 `%w` 包装的原始错误。
3. **什么时候用自定义错误类型而不是哨兵错误？** 需要携带结构化信息（字段名、码、原因）时。
4. **幂等怎么在 Go 里体现？** 同输入同结果；实现上是「先查后返回/唯一索引兜底」，不是靠代码注释。

---

## 9. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
