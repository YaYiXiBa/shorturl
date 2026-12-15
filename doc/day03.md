# Day3 操作手册 · 跳转接口与短码生成

> 目标：让短码真正可用——`GET /{code}` 能 302 跳回原链接，短码从「数字字符串」升级为 base62。
> 今天第一次接触「带路径参数」的路由，也第一次认真看字符串和字节。

---

## 0. 开始前先回答三个问题

1. **跳转接口的输入输出是什么？** 输入路径里的 `code`（如 `/abc123`），输出是一个 302 响应和一个 `Location` 头。
2. **为什么用 302 而不是 301？** 301 会被浏览器缓存，一旦目标 URL 想改或者要统计，客户端根本不回源。302 是「临时跳转」，每次都会回来问。
3. **短码为什么要 base62？** 自增 ID 转 10 进制会很长；62 个字符的字母表（`0-9A-Za-z`）用同样位数能表示更多 ID，也更短。

---

## 1. 为什么不用 hash 生成短码

### 三种常见方案

| 方案 | 做法 | 问题 |
|---|---|---|
| hash | 对 URL 算 hash，取前几位 | 会**碰撞**（两个 URL 同 hash）；为了防碰撞要查重重算 |
| 随机串 | `rand` 生成 6 位 | 有碰撞可能；短码不可预测但需要存「已用」集合 |
| **自增 ID → base62** | 数据库自增 id 转 62 进制 | 不会碰撞、可逆；但短码**可枚举**（能猜出下一个） |

### 为什么今天选自增 + base62

- 简单可控、无碰撞、短码固定长度增长（短链服务经典做法）。
- 可枚举是已知代价：现实中通过加随机前缀/混淆解决，不是本项目的重点。面试被问到时，你要能说出这个取舍。

### 你要能回答的

- [ ] hash 方案为什么可能碰撞？怎么缓解？
- [ ] 自增短码的「可枚举」到底意味着什么安全问题？

---

## 2. `pkg/convert`：base62 编解码

### 这一句在说什么

- `Encode(n uint64) string`：把整数变成 base62 字符串。
- `Decode(s string) (uint64, error)`：把字符串还原成整数，非法字符要报错。
- 你现在项目里的 `internal/service/service.go` 已经有雏形，但它放在 service 包里；按目录约定，**放到 `pkg/convert`**（可复用的纯函数）。

### 先复习进制转换

十进制转 base62 就是「不断取余、除以底数，余数从后往前排」：

```
n = n % 62 -> 取对应字母，放当前位置
n = n / 62
重复直到 n == 0
```

用二进制理解一样：`5` → `101` 就是 `5%2=1`、`2%2=0`、`1%2=1`，倒过来拼。

### 动手顺序（先想再写）

1. 定义字母表常量：`const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"`，以及 `const base = 62`。
2. `Encode`：边界 `n == 0` 返回 `"0"`；用定长数组 `buf [11]byte` 避免反复拼接字符串（`11` 是因为 62^11 > 2^64，足够）。
3. `Decode`：**先建一个字符 → 数值的映射**，然后逐位累加。
4. **溢出检查**：`n*62 + v` 可能溢出 uint64，先判断 `n > (^uint64(0)-v)/base`。

### 对照实现（不要直接抄）

```go
package convert

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = 62
)

var decodeMap [256]int

func init() {
	for i := range decodeMap {
		decodeMap[i] = -1 // 注意：零值是 0，不是 -1，必须初始化！
	}
	for i := 0; i < len(alphabet); i++ {
		decodeMap[alphabet[i]] = i
	}
}

func Encode(n uint64) string {
	if n == 0 {
		return string(alphabet[0])
	}
	var buf [11]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = alphabet[n%base]
		n /= base
	}
	return string(buf[i:])
}

func Decode(s string) (uint64, error) {
	var n uint64
	for i := 0; i < len(s); i++ {
		v := decodeMap[s[i]]
		if v < 0 {
			return 0, errors.New("invalid base62 character")
		}
		if n > (^uint64(0)-uint64(v))/base {
			return 0, errors.New("base62 decode overflow")
		}
		n = n*base + uint64(v)
	}
	return n, nil
}
```

### ⚠️ 你现有代码的两个坑

1. **`decodeMap` 零值是 0**。你原来的代码里 `decodeMap` 从没初始化，`if v < 0` 永远不成立 → 非法字符不会报错。修法：在 `init()` 里先把所有位置设成 `-1`（如上）。这也是「零值」的实战坑。
2. **`init()` 函数**：包被 import 时自动执行一次，适合初始化查找表。这是标准库很多包的做法。

### 你要能回答的

- [ ] 为什么用 `[11]byte` 而不是 `[]byte`？（数组 vs slice：长度固定、栈上分配）
- [ ] `string(buf[i:])` 做了什么？（复制字节成新的字符串，因为字符串不可变）
- [ ] 不初始化 `decodeMap` 为什么会导致「非法字符不报错」？

---

## 3. 字符串、字节与 rune

### 为什么要理解这个

base62 只用 ASCII，看起来很简单；但一旦涉及中文（Day1 测试用的 `你`），你就得知道 `len("你")` 是 3 不是 1。

### 三点

- **string 是不可变的字节序列**（底层 `{ptr, len}`），`len(s)` 是**字节数**。
- **rune = int32 别名**，代表 Unicode 码点。`for _, r := range s` 按 rune 遍历，`for i := 0; i < len(s); i++` 按字节。
- **`string` ↔ `[]byte` 转换会复制**，在热路径上有开销。短码拼接用 `[]byte` 缓冲区再一次性转 `string`，就是为了少复制。

### 你要能回答的

- [ ] `len("你")` 是多少？为什么？
- [ ] `for i, c := range "你"` 里，`i` 和你以为的一样吗？（`i` 是字节偏移，不是序号）

---

## 4. `GET /{code}` 跳转接口

### 这一句在说什么

标准库 `ServeMux` 在 Go 1.22+ 支持 `GET /{code}` 这种路径参数写法；如果用旧版本，则要自己从 `r.URL.Path` 里截取。**看你的 Go 版本（1.27），直接用这种模式匹配即可**：

```go
mux.HandleFunc("GET /{code}", h.Redirect)
// handler 里：
code := r.PathValue("code")
```

### 动手顺序

1. service 里加 `Resolve(ctx, code)`：查不到返回 `ErrCodeNotFound`（Day2 定义的）。
2. handler：
   - 取 `code`；
   - 调用 service；
   - 找不到 → 404 JSON；
   - 找到 → 设置 `Location` 头，`w.WriteHeader(http.StatusFound)`（302）。
3. **302 之后 body 可以是空的**，不用返回 JSON。

```go
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	u, err := h.svc.Resolve(r.Context(), code)
	if err != nil {
		writeError(w, err) // 复用 Day2 的统一映射，404
		return
	}
	http.Redirect(w, r, u.URL, http.StatusFound)
}
```

`http.Redirect` 会自动设置 302 + `Location`，还会写一个 HTML 小页面，是标准库提供的便利。

### 两个细节

- 路由注册的顺序和冲突：`/api/shorten` 和 `/{code}` 不冲突（前缀不同），但如果后面有 `/api/...`，注意 `/{code}` 会不会把 `/api` 也吃掉——**在标准库里按最长匹配，`"{code}" 匹配单段且不会跨 `/`**，所以 `/api/shorten` 不会被它抢。
- `Resolve` 返回的 `u *model.ShortURL` 判空：如果查不到时返回 nil 且 err 为 nil，会 panic——这是接口设计要明确「错误必须返回」。

### 你要能回答的

- [ ] 302 和 301 的区别？为什么短链用 302？
- [ ] `r.PathValue` 是什么时候的标准库特性？（Go 1.22+）

---

## 5. 用自增 ID 生成短码

### 这一句在说什么

day1 用的是 `strconv.FormatUint(seq, 10)`，现在改成 `convert.Encode(seq)`：

```go
seq++ // 今天先不加锁
code := convert.Encode(seq)
```

### 为什么今天还不加锁

并发下 `seq++` 会丢失更新，这是 Day4 的主题。今天先保持简单，让跳转也跑通。**你会在 Day4/Dya10 之间不断回到这一行**，这是故意的。

### 验证

```bash
go run ./cmd/api

# 创建
curl -X POST http://localhost:8080/api/shorten -H "Content-Type: application/json" -d "{\"url\":\"https://example.com\"}"
# 拿返回的 code
curl -i http://localhost:8080/<code>
# 应看到 302 和 Location: https://example.com
```

### 你要能回答的

- [ ] 为什么「跳转接口」比「创建接口」更能暴露路由问题？（路径变量、通配匹配）
- [ ] 如果短码里有 `/` 或空格，路由会怎样？（所以字母表只取安全字符）

---

## 6. 今天的检查清单

- [ ] `convert.Encode/Decode` 能往返（`Decode(Encode(n)) == n`）
- [ ] 非法字符 Decode 返回错误（修掉 decodeMap 的坑后）
- [ ] `GET /{code}` 查到 → 302 + Location；查不到 → 404 JSON
- [ ] `/api/shorten` 仍能正常创建
- [ ] `len("你")`、range 遍历你能解释清楚

---

## 7. 今天要记住的问答

1. **短码方案怎么选？** 自增 + base62 简单无碰撞但可枚举；hash 短但有碰撞；随机串需要查重。面试要能说出取舍。
2. **为什么用 302？** 301 会被浏览器缓存，无法统计、无法更新目标。
3. **`len(s)` 是什么？** 字节数；字符数用 `utf8.RuneCountInString(s)`。
4. **base62 解码要防什么？** 非法字符和整数溢出。
5. **字符串不可变意味着什么？** 拼接是复制，热路径用 `[]byte`/`strings.Builder`。

---

## 8. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
