# P4 · 持久化 · 测试 · 收尾

> 目标：数据落 MySQL，补齐测试与优雅关闭，最后全链路走查复盘。

## 交付物

1. **MySQL + GORM**：Docker 起库，建 `short_urls` 表（`code`、`url` 唯一索引）；实现 DB 版 Repository，接口签名不变，service 不改。
2. **计数**：SQL 原子自增 `visits = visits + 1`，避免先读再写导致的丢失更新；认识热点行竞争。
3. **测试**：Encode / Decode / 校验逻辑写 table-driven 单测，覆盖非法输入与边界；`httptest` 测 handler；`go test -race`；可选 benchmark 看 `allocs/op`。
4. **优雅关闭**：监听 `SIGINT` / `SIGTERM`，`srv.Shutdown(ctx)` 等在途请求处理完再退出，停掉后台 goroutine。
5. **复盘**：全链路走查 handler / service / repository 职责，汇总真实踩坑清单，更新 README。

## 机制要点

### 幂等

- 先查后插在并发下有窗口（两个请求都查不到都去插），必须靠唯一索引兜底；插入冲突后再查一次返回已有记录。
- `url` 唯一索引挡重复长链，`code` 唯一索引挡短码冲突。

### GORM 与连接池

- `WithContext(ctx)` 把超时 / 取消传进 SQL 执行；`?` 占位符参数化查询防注入，不要字符串拼接 SQL。
- `gorm.ErrRecordNotFound` 用 `errors.Is` 判断；链式调用每次返回新会话（克隆 + 累积条件），不要复用一个已带条件的 `*gorm.DB`。
- 连接池（底层 `database/sql`）：`SetMaxOpenConns` / `SetMaxIdleConns` / `SetConnMaxLifetime`，避免打满数据库或被服务端断开。
- 事务边界：只包必须一起成功的写操作，事务里不做网络调用、不跑慢查询。
- `AutoMigrate` 仅限开发期；生产环境用显式迁移脚本。

### 测试

- `t.Errorf` 标记失败但不停止后续断言，`t.Fatalf` 立即停止；`t.Run` 分子测试便于定位失败用例。
- 只 `fmt.Println` 打印、不断言的不算测试。
- benchmark 看 `ns/op`、`B/op`、`allocs/op`；`allocs/op` 是观察内存分配的关键指标。

### 优雅关闭

- `ListenAndServe` 放 goroutine，主 goroutine 才能收到信号；`Shutdown(ctx)` 的 ctx 是等待上限，超时强制退出。
- `os.Exit` 直接终止进程，不执行 defer；清理逻辑依赖 defer 时注意退出方式。
- **defer 三问（面试点）**：LIFO 后进先出；参数在 defer 语句执行时求值；defer 可以修改具名返回值（在 return 赋值之后、真正返回之前执行）。

## 验收

- 重启后数据不丢；并发计数不丢失。
- 测试通过，`-race` 干净；重复提交同一 URL 返回同一短码。
- Ctrl+C / SIGTERM 后，在途请求处理完再退出；pprof 能看到 goroutine 随请求结束回落。

## 按需查阅

GORM 钩子 / 软删除、`database/sql` 细节、`testing.B` 基准测试 API、`os/signal`。
