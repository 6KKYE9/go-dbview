# go-dbview

想翻翻本地 SQLite 里存了啥，装个数据库客户端动辄几百兆，不如浏览器开个网页看。

SQLite 浏览器，纯 Go（用 `modernc.org/sqlite`，不需要 cgo，Windows 上开箱即用）。

## 用法

```bash
go run . -db app.db                  # 列出所有表及字段
go run . -db app.db -table users -n 20   # 预览 users 表前 20 行
go run . -db app.db -serve -addr :8081   # 启动 Web 界面
```

Web 界面能列出表、点开看前 50 行预览，还有 `/api/query?q=SELECT...` 接口做只读查询（只放行 SELECT/PRAGMA，写操作直接拦掉）。表名都过了标识符白名单，避免注入；查询参数也只允许只读语句，别拿去当通用 SQL 控制台。
