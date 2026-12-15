# Day8 操作手册 · 接入 MySQL：GORM

> 目标：把内存存储换成 MySQL + GORM。数据重启不丢，Day5 定义的 `Repository` 接口今天真正体现价值——**service 一行不用改**。
> 这是数据库日，也是第一次用外部依赖、第一次碰「反射驱动」的框架。

---

## 0. 开始前先回答三个问题

1. **为什么要换？** 内存 map 重启就没了，也不能多实例部署。
2. **表长什么样？** `short_urls`：`id`、`code`、`url`、`visits`、`created_at`。
3. **接口会变吗？** 不变。`Repository` 的 `Create/GetByCode/IncrVisit` 换成 DB 实现，函数签名一样，service 完全不动。

---

## 1. 本地起 MySQL 与建表

### 用 Docker（推荐）

```bash
docker run -d --name shorturl-mysql \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=shorturl \
  -p 3306:3306 mysql:8
```

### 建表（先用 SQL，别急着 AutoMigrate）

```sql
CREATE TABLE short_urls (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  code       VARCHAR(16)  NOT NULL,
  url        VARCHAR(2048) NOT NULL,
  visits     BIGINT       NOT NULL DEFAULT 0,
  created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_code (code),
  UNIQUE KEY uk_url (url)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### 两个索引各管什么

- `uk_code`：短码唯一 → 查询按 code 走索引。
- `uk_url`：长链接唯一 → **幂等**：同一 URL 重复提交时数据库挡住重复插入。

> 关键理解：幂等不是靠「先查再插」的代码判断（并发下有窗口），而是靠**唯一索引兜底**；代码里「先查」只是优化。

### 你要能回答的

- [ ] 为什么 `code` 和 `url` 都要唯一索引？各自防什么？
- [ ] 「先查后插」并发下会出什么问题？怎么办？

---

## 2. 模型与字段映射（GORM tag）

### 这一句在说什么

「model tag 与字段映射」= GORM 通过结构体 tag 把你写的 struct 映射到表：

```go
type ShortURL struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"-"`
	Code      string    `gorm:"column:code;size:16;uniqueIndex" json:"code"`
	URL       string    `gorm:"column:url;size:2048;uniqueIndex" json:"url"`
	Visits    int64     `gorm:"column:visits;default:0" json:"visits"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
```

- `gorm:"primaryKey"` 等就是 GORM 的 tag，和 `json:"..."` 一个位置，运行时反射读取。
- **默认命名规则**：字段 `CreatedAt` → 列 `created_at`、`ShortURL` → 表 `short_urls`（蛇形 + 复数）。所以很多 tag 其实可以省略，但显式写更清楚。

### 你要能回答的

- [ ] GORM 怎么知道字段对应哪个列？（反射读 tag + 命名规约）
- [ ] 为什么 `ID` 加了 `json:"-"`？（内部主键不对外暴露）

---

## 3. 引入 GORM 并实现 DB Repository

### 命令

```bash
go get gorm.io/gorm gorm.io/driver/mysql
```

### 连接

```go
dsn := "root:root@tcp(127.0.0.1:3306)/shorturl?parseTime=true&loc=Local"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
```

- `parseTime=true`：让 MySQL 的 DATETIME 解析成 `time.Time`（否则是 `[]byte`）——**这个参数忘了，`CreatedAt` 永远是零值**。
- `loc=Local`：时区处理，Day9 配置化时再细看。

### 实现接口

```go
type gormRepository struct {
	db *gorm.DB
}

func (r *gormRepository) GetByCode(ctx context.Context, code string) (*model.ShortURL, error) {
	var s model.ShortURL
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, service.ErrCodeNotFound
	}
	return &s, err
}
```

- **`WithContext(ctx)`**：把 Day7 的超时/取消传进 SQL 执行（GORM 底层用 `database/sql`）。
- `Where("code = ?", code)`：`?` 占位符 = 参数化查询，防 SQL 注入；**不要用字符串拼接**。
- 错误是 `gorm.ErrRecordNotFound`，要用 `errors.Is` 判断（Day2 学的错误链）。

### 链式调用本质

`r.db.WithContext(ctx).Where(...).First(...)` 每次返回**新的** `*gorm.DB`（克隆 + 累积条件）。所以：

- 不要在多处复用一个已带条件的 `*gorm.DB`，条件会叠加。
- 「链式」不是「同一个对象改来改去」，而是每次生成新会话。

### 你要能回答的

- [ ] `Where` 链式调用为什么能累积条件？复用同一个 `*gorm.DB` 会怎样？
- [ ] `ErrRecordNotFound` 和普通 error 怎么区分？

---

## 4. 幂等的两种实现

### 方案 A：先查再插

```go
if exist, _ := r.FindByURL(ctx, url); exist != nil {
	return exist.Code, nil
}
// 插入，若撞唯一索引 → 查出已有记录返回
```

### 方案 B：`INSERT ... ON DUPLICATE KEY UPDATE` / `Clauses(clause.OnConflict{})`

```go
db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&s)
```

- 并发下方案 A 有窗口（两个请求都查不到都去插），所以必须有 `uk_url` 兜底，插入失败再查一次。
- 方案 B 一次 SQL 解决，但在 MySQL 上要注意 `DoNothing` 需要指定冲突列。

### 你要能回答的

- [ ] 幂等实现为什么必须配合唯一索引？
- [ ] 「先查后插」和「数据库约束」分别解决什么问题？

---

## 5. 访问计数：SQL 原子自增

### 这一句在说什么

「访问计数改 SQL 原子自增（`UPDATE ... SET visits = visits + 1`）」：

```go
func (r *gormRepository) IncrVisit(ctx context.Context, code string) error {
	res := r.db.WithContext(ctx).Model(&model.ShortURL{}).
		Where("code = ?", code).
		UpdateColumn("visits", gorm.Expr("visits + 1"))
	return res.Error
}
```

### 为什么用 SQL 自增而不是先读再写

- 先读再写（`visits = old + 1`）在并发下会**丢失更新**（两个请求读到同一个旧值）。
- SQL 的 `visits = visits + 1` 在数据库里是原子操作（行锁），不会丢。
- 但这会让同一行被频繁加锁 → **热点行竞争**，高并发下是瓶颈。面试常问「怎么分摊」：分片计数、异步聚合、批量更新。

### `UpdateColumn` vs `Updates`

- `UpdateColumn` 跳过 GORM 的钩子和自动时间戳，适合纯计数。
- 注意返回值/影响行数，`RowsAffected == 0` 可能说明 code 不存在（要看业务）。

### 你要能回答的

- [ ] 为什么 `UPDATE visits = visits + 1` 不会丢更新？
- [ ] 热点行竞争的解决方法有哪些？

---

## 6. 连接池与 `database/sql`

### 这一句在说什么

GORM 底层是 `database/sql`。连接池参数在 `sql.DB` 上：

```go
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(20)            // 最大连接数
sqlDB.SetMaxIdleConns(10)            // 空闲连接数
sqlDB.SetConnMaxLifetime(time.Hour)  // 连接最长存活
sqlDB.SetConnMaxIdleTime(10 * time.Minute)
```

### 为什么必须设置

- MySQL 有最大连接数限制；默认无限制，流量大时会把库打满。
- 连接过长可能被服务端断开；设 `ConnMaxLifetime` 让连接能更新。

### 你要能回答的

- [ ] 连接池参数各自解决什么问题？
- [ ] `SetMaxOpenConns` 太小会怎样？太大呢？

---

## 7. 事务、钩子与软删除（了解即可）

### 事务

```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&s).Error; err != nil {
		return err
	}
	return nil
})
```

事务的边界/风险：别在事务里做网络调用、别把大查询放事务里。

### 钩子

`BeforeCreate` / `AfterCreate` 等会在创建前后自动执行（通过反射调用方法）。

### 软删除

给模型加 `DeletedAt gorm.DeletedAt`，删除变成 `UPDATE deleted_at`，查询自动加 `WHERE deleted_at IS NULL`。了解即可。

### 你要能回答的

- [ ] 事务里为什么不能做慢操作？
- [ ] 软删除对查询有什么影响？

---

## 8. AutoMigrate 的能力与局限

### 能力

根据 struct 自动建表/加列（`db.AutoMigrate(&model.ShortURL{})`），适合开发期。

### 局限（面试常问）

- 不会删列、改列类型、改索引（很多 DDL 不支持）。
- 生产环境应该用迁移脚本（migrate 工具），而不是 AutoMigrate。
- 不同数据库方言行为不一致。

---

## 9. 今天的检查清单

- [ ] Docker 起 MySQL，建好 `short_urls` 表
- [ ] GORM 连接成功，`parseTime=true` 生效（`CreatedAt` 不是零值）
- [ ] DB Repository 实现 `Create/GetByCode/IncrVisit`，service 代码不变
- [ ] 重复提交同一 URL 返回同一个 code（唯一索引幂等）
- [ ] 并发 100 次 `IncrVisit` 后 `visits == 100`
- [ ] 你能说清链式调用、`WithContext`、`ErrRecordNotFound`、SQL 注入防护

---

## 10. 今天要记住的问答

1. **AutoMigrate 为什么不适合生产？** 不支持所有 DDL 变更；线上变更要用显式迁移脚本。
2. **GORM 怎么拼 SQL？** 链式构建 SQL 语句，参数用占位符（预编译）防注入。
3. **事务边界怎么定？** 只把必须一起成功的写操作放进去，别放网络/慢查询。
4. **连接池参数的意义？** 控制并发连接数，避免打满数据库或被服务端断开。

---

## 11. 收尾：写你的踩坑记录

- 现象：
- 原因：
- 解决/怎么讲：
