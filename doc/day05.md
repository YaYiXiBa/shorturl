# Day5 操作手册 · 统计查询接口

> 目标：`GET /api/stats/{code}` 返回某个短链的访问量、创建时间，并能按访问量排序。
> 今天第一次把「接口（interface）」抽象出来，也是理解 Go 组合、方法集、`range` 语义的一天。

---

## 0. 开始前先回答三个问题

1. **这个接口给谁看？** 管理端/用户想知道「这条短链被访问了多少次」。
2. **数据从哪来？** 内存里的 `ShortURL` 记录（Day4 已经维护了 `Visits`）。
3. **为什么今天要抽 `Repository` 接口？** 因为 Day8 要把内存换成 MySQL——如果业务直接依赖具体的内存实现，换存储就要改业务代码。

---

## 1. 先看数据模型：`Visits` 字段

### 必须有的字段

```go
type ShortURL struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Visits    int64     `json:"visits"`
	CreatedAt time.Time `json:"created_at"`
}
```

- `Visits` 用 `int64` 而不是 `int`：计数是单调递增的，`int` 在 32 位平台可能溢出。
- JSON tag 和 Day1 一样：Go 字段名 `Visits` ↔ JSON `visits`。

### 为什么 `CreatedAt` 用 `time.Time`

- 存「什么时候创建」，要能序列化成 JSON。
- `time.Time` 的 JSON 序列化是 RFC3339 格式（`2026-12-15T21:00:00+08:00`）。**时区问题** Day9 配置化时再碰。

---

## 2. 定义 `Repository` 接口

### 这一句在说什么

「定义 `Repository` 接口（`Create`/`GetByCode`/`IncrVisit`），内存实现 + 后续 DB 实现都满足它」：

```go
package repository

type Repository interface {
	Create(ctx context.Context, s *model.ShortURL) error
	GetByCode(ctx context.Context, code string) (*model.ShortURL, error)
	IncrVisit(ctx context.Context, code string) error
}
```

接口只写「做什么」，不写「怎么做」。内存实现和 DB 实现都写这几个方法，就自动满足。

### 为什么这值得做

- **Go 的接口是隐式实现**：不需要 `implements`，方法签名对上就行（Java 的 `implements` 显式声明不同）。
- **小接口**：接口越小越容易组合（标准库 `io.Reader` 只有一个方法）。
- **可测试**：service 依赖接口，测试时可以塞假实现。

### 你要能回答的

- [ ] Go 接口和 Java 接口的本质差别？（隐式 vs 显式、鸭子类型）
- [ ] 「小接口更利于组合」是什么意思？

---

## 3. `range` 的拷贝语义

### 这一句在说什么

「`range` 遍历是值拷贝：遍历中改元素无效，要改得用下标 `for i := range s`」。

```go
for _, s := range list {
	s.Visits = 0 // 改的是副本，list 里没变
}
for i := range list {
	list[i].Visits = 0 // 用下标才能改到原元素
}
```

### 为什么会这样

`range` 声明了新的循环变量 `s`，每轮把元素赋值进去。改 `s` 只改变量，不改变原 slice 里的值。

### 什么时候要注意

- 遍历**值类型**（struct、数组）且需要修改 → 用下标。
- 遍历 `*ShortURL` 指针时改 `s.Visits` 会改到原对象（因为指针指向同一个东西）——这里是「值 vs 指针」的实际影响。

### 你要能回答的

- [ ] `for _, v := range []T` 里，`v` 每次都是新变量还是复用？（Go 1.22+ 每轮新变量）
- [ ] 为什么给 `list` 的元素是结构体会影响「改元素」的行为？（拷贝 vs 指针）

---

## 4. 查询接口：`GET /api/stats/{code}`

### 这一句在说什么

- 路径参数 `code` → 查 repository → 返回 JSON。
- 查不到 → `ErrCodeNotFound` → 404。

```go
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	s, err := h.svc.Stats(r.Context(), code)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}
```

### 返回结构

可以返回整个 `ShortURL`，也可以定义专门的响应 DTO：

```go
type StatsResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Visits    int64     `json:"visits"`
	CreatedAt time.Time `json:"created_at"`
}
```

DTO 的好处是「对外字段」和「内部字段」解耦。今天直接用 `ShortURL` 也可以，但要知道为什么会有 DTO 这个概念。

### 你要能回答的

- [ ] 什么时候需要单独的响应 DTO？
- [ ] 查询接口为什么不改数据，也需要 `ctx`？（Day7 会讲）

---

## 5. 按访问量排序

### 这一句在说什么

「给列表加按访问量排序（slice + `sort`）」——先把 map 里的记录收集成 slice，再排序。

### 为什么不能直接排 map

map 是无序的，不能按 key/value 排序。要**先转成 slice**，再对 slice 排序。

### 排序接口有新旧两套

```go
// 老式（Go 1.8 前就有的 sort.Sort，要自己实现接口）
sort.Sort(byVisits(list))

// 新式（Go 1.21+ 的 slices 包）
slices.SortFunc(list, func(a, b *model.ShortURL) int {
	return cmp.Compare(b.Visits, a.Visits) // 降序
})
```

选一个用，理解它们的关系：老式是「类型实现 `sort.Interface`（Len/Less/Swap）」，新式是函数式比较。**`slices.SortFunc` 依赖泛型**（Go 1.18+）。

### 你要能回答的

- [ ] map 的遍历顺序是随机的吗？为什么？
- [ ] `sort.Sort` 和 `slices.SortFunc` 各需要什么前提？

---

## 6. `sync.Map` 做热点缓存（可选）

### 这一句在说什么

「用 `sync.Map` 做热点短码的本地缓存（可选）」= 把「短码 → 记录」的读缓存放到一个并发安全的 map 里，避免每次都走 repository。

### `sync.Map` 的适用场景

- **读多写少、key 相对稳定**（比如读远的配置、热点键）。
- 它内部是两套 map（读 map + 写 map），能减少锁竞争，但写多了反而慢。
- 相比普通 `map` + `RWMutex`：`sync.Map` 不用自己写锁，但遍历/删除语义不同，类型是 `any`（要断言）。

### 动手（可选）

- 启动时/第一次查询时把热点 code 放进 `cache sync.Map`。
- 缓存命中 → 直接返回；未命中 → 查 repository 再放进去。
- 写（创建/更新）时**要失效**对应 key——今天先想清楚「什么时候删缓存」。

### 你要能回答的

- [ ] `sync.Map` 和 `map + RWMutex` 的区别？什么时候用哪个？
- [ ] 缓存和数据库的数据不一致怎么发生？怎么解决？

---

## 7. 值接收者 vs 指针接收者

### 这一句在说什么

「方法接收者（值 vs 指针）」——方法可以定义在 `T` 或 `*T` 上。

### 区别

```go
func (r memRepository) Save(...)    {} // 值接收者：拷贝一份
func (r *memRepository) Save(...)   {} // 指针接收者：能改原对象
```

- 值接收者操作的是**副本**，不能修改原对象。
- 指针接收者能修改原对象。
- **方法集规则**：`*T` 的方法集包含 T 和 *T 的方法；`T` 的方法集只包含 T 的方法。这决定了「`T` 能不能满足某个接口」。

### 选型建议

- 需要修改状态、结构体较大 → 指针接收者。
- 只读、结构体小 → 值接收者也可以。
- **同一种类型的方法保持一致**，别混用。

### 你要能回答的

- [ ] 值接收者的方法里改了字段，原对象会变吗？
- [ ] 为什么 `*T` 能实现接口，`T` 不一定能？

---

## 8. 类型断言与 type switch

### 这一句在说什么

接口里存的是具体类型，取出来要用**类型断言**：

```go
v, ok := x.(string)  // ok 为 false 时不 panic
s := x.(string)      // 类型不对直接 panic

switch v := x.(type) {
case string:
	...
case int:
	...
}
```

### 什么时候会用到

- 从 `sync.Map` 取出的值是 `any`，要断言成 `*model.ShortURL`。
- `errors.As` 其实也是基于类型断言的思想。

### 你要能回答的

- [ ] `x.(T)` 失败会怎样？怎么安全地判断？
- [ ] `switch x.(type)` 有什么限制？（可匹配多个类型，是接口值专属语法）

---

## 9. 今天的检查清单

- [ ] `GET /api/stats/{code}` 能返回访问量、创建时间
- [ ] 按访问量排序（降序）能跑通
- [ ] `Repository` 接口定义好，内存实现满足它
- [ ] 你能说清「值接收者改副本」「range 拷贝」「接口隐式实现」
- [ ] （可选）`sync.Map` 缓存能命中并失效

---

## 10. 今天要记住的问答

1. **Go 接口为什么隐式实现？** 解耦：实现方不需要知道接口存在；同一个类型可以满足多个接口。
2. **`sync.Map` 适合什么场景？** 读多写少、key 稳定；不适合频繁写和需要遍历的场景。
3. **缓存和数据库一致性怎么处理？** 写后更新/删除缓存；或设置短 TTL 允许短暂不一致。
4. **方法集与接口？** 接口要求的方法必须都在值/指针的方法集中，才能赋值给接口变量。

---

## 11. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
