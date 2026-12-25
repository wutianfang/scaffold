# 个人助理 Scaffold

个人使用的在线事项、项目和健身记录工具。Go 服务内嵌 React 页面，通过 SQLite 保存数据。手机和桌面共享自定义视图。使用北京时间，每天凌晨 4 点换日。

## 本地运行

开发环境使用 Go 1.27.5、Node.js 24 和 pnpm 11。在仓库根目录执行以下命令，先构建前端供 Go 嵌入。仅运行编译好的服务时无需 Node.js。

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web run build
go test ./...
go build -o bin/scaffold.exe ./cmd/server
```

在 Windows 上运行 `.\bin\scaffold.exe`，访问 [本地应用](http://127.0.0.1:8080)。也可以直接执行 `go run ./cmd/server`。默认库为当前目录下的 `data/scaffold.db`，可用 `-db` 更改。首次打开空库自动建表并填入分类。开发前端时另开终端执行 `pnpm --dir web run dev`，Vite 会将 API 转发到本机 8080 端口。改动前端后重新构建并编译才能更新嵌入页面。

## 历史导入

已有数据的库直接启动即可。仅在首次迁移时将两份 UTF-8 导出文件 `项目.md` 和 `代办项.md` 放在 `data/`，在空业务库执行一次以下命令。

```sh
go run ./cmd/import -dir data -db data/scaffold.db
```

导入会校验源文件、项目引用、完成状态和外键。保留每条事项，失败回滚，拒绝向已有业务记录的库追加数据。历史健身文本保留在原事项中，待确认解析规则后再生成训练明细。详见[导入说明](docs/05-import.md)。

健身、正念和冲击由导入程序绑定到项目 ID。手工使用空库时，先创建对应项目，再在 `app_settings` 为 `workout_project_id`、`mindfulness_project_id`、`impact_project_id` 配置 `value_json`，值为相应项目的数字 ID。未配置时无法新建训练，相应仪表盘计数为零。

## 使用与部署

- 待办、已完成、待排期和进行中项目使用固定规则。在全部事项或全部项目中可调整筛选、分组、排序和列，另存为自定义视图。统计展示含本周在内的 26 周。
- 训练、动作、分组单独存储。取消事项完成会保留训练。删除训练或关联事项会一起软删除关联记录。仍有事项的项目不能删除。
- 服务没有登录功能，默认只监听本机。远程访问请通过有访问控制的私网入口。指定 `-https`、`-cert` 和 `-key` 可同时启用 HTTPS，传入 `-http=` 可关闭 HTTP。示例使用本机证书和私钥。
- 数据、备份和密钥存放在 Git 忽略的目录。备份前先正常停止服务并复制数据库及同名 WAL 文件，或在运行时使用 SQLite 的备份工具。升级前建议保留独立备份。

```sh
go run ./cmd/server -http= -https 127.0.0.1:8443 -cert certs/server.pem -key certs/server.key
```

[设计文档和交互原型](docs/README.md) · [数据库迁移](internal/database/migrations/001_initial.sql) · [接口路由](internal/httpapi/api.go)

## Agent 接入

健身查询、录入与修改支持 MCP 和 curl 两种方式。已连接 MCP 时可以直接用工具。没有 MCP 时，[健身 Skill](.agents/skills/workout-assistant/SKILL.md) 可通过脚本访问同一服务。详见 [接入文档](docs/06-mcp.md)。
