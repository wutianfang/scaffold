# 02　技术架构

## 运行形态

单个 Go 进程提供 JSON API 和编译后的前端，SQLite 文件放在独立可写目录。开发时由 Vite 代理同源 /api，生产时 go:embed 嵌入静态资源。前端使用哈希路由，API 和静态文件缺失均返回各自的 404。Node 仅用于构建。源码和构建不依赖仓库 data/，默认数据库在该目录。一次性导入单独传入路径。

| 层 | 选择 | 责任 |
| --- | --- | --- |
| 界面 | React、TypeScript、Vite、自定义组件、CSS 变量 | 桌面网格、移动卡片、详情、表单共用字段元数据 |
| 表格 | TanStack Table 与 Virtual | DOM 渲染、自定义组头、列设置、按需加载。健身矩阵和纵向明细单独布局 |
| 状态 | TanStack Query、React Context | 服务端快照由 Query 管理，临时界面状态和表单由 React 管理 |
| 图表 | ECharts | 展示后端按周聚合的序列 |
| 服务 | net/http、encoding/json、slog、database/sql、embed | 单体按模块划分，业务校验集中在服务层 |
| 数据 | modernc.org/sqlite | 纯 Go 驱动，无 ORM、缓存服务、消息队列或运行期 Node |

服务和导入入口分别位于 cmd/server 和 cmd/import。internal/database 管理连接和迁移，internal/httpapi 包含接口与业务规则，web/src 存放前端。优先级等静态配置进构建或外部配置，依赖实际记录的 ID 存在数据库。

## 启动与缓存

- 页面启动时预加载 `/api/bootstrap` 并显示加载画面。API 保持 `no-store`，用户记录不写入持久化前端缓存。
- 支持 gzip 的客户端可接收压缩的 JSON、HTML、CSS、JS 和 SVG。Go 启动时预压缩静态资源，按请求压缩 API 响应。小于 1 KiB 或压缩后没有变小的内容保留原文。
- 浏览器对入口页和清单每次重新校验 ETag。Vite 生成的带内容哈希的 `/assets/` 文件缓存一年，其他静态资源缓存一天。该目录只存放带哈希的产物。
- iPhone 主屏幕启动图适配 402 × 874 点、三倍像素比的竖屏。移动端标题栏以不透明白底覆盖顶部安全区，内容只预留一次栏高。

## 数据集与视图

事项从服务端分页读取，项目和分类等小表随初始化接口加载。列、排序和分组使用固定字段。事项支持关键词、项目、分类、优先级、完成状态、计划或完成日期等条件组合。相对日期按后端返回的业务今天重算。已保存视图使用带版本号的 JSON，包含筛选、排序、分组和列配置，关联条件使用 ID。采用单层条件和单字段分组、排序，暂未实现任意嵌套条件树或通用聚合查询。

服务端从白名单生成排序和分组 SQL，值通过参数绑定。按相同条件计算总数和分组数，以 ID 作为稳定排序的最后一项。列表使用 limit、offset 分页，桌面使用虚拟滚动。健身列表先分页训练，再批量获取对应动作和组。

## 实际接口

| 接口 | 用途 |
| --- | --- |
| GET /api/bootstrap | 项目、分类、视图、优先级、业务日和固定视图计数 |
| GET /api/items，GET /api/items/{id} | 按视图和条件分页、读取详情 |
| POST /api/{items,projects,views} | 新增事项、项目或视图 |
| GET /api/workouts，GET /api/workouts/{id} | 训练列表可按训练月份 `month=YYYY-MM` 查询，单次训练含关联事项和明细 |
| POST /api/workouts，POST /api/workouts/{id}/exercises，POST /api/exercises/{id}/sets | 新建训练、追加动作和组 |
| PATCH、DELETE /api/{items,projects,views,workouts,exercises,sets}/{id} | 修改字段和软删除 |
| GET /api/dashboard/weekly | 正念、冲击两个连续周序列 |

PATCH 缺省字段保持不变，显式 null 仅清空可空字段。写入成功后刷新受影响的查询。遇到失败时显示错误。运行期间通过业务日定时器和页面恢复事件更新数据。

## 运行与验证

- 默认 HTTP 仅监听 127.0.0.1:8080。可独立启用 HTTPS，配置监听地址、证书和私钥路径，两个端口可并存，至少启用一个。证书无效时明确报错，不静默回退。也可由 Tailscale Serve 终止 HTTPS。无登录服务只应在授权的私网入口可达。证书、密钥、真实数据和备份均不进仓库。
- PWA 配置 manifest、standalone、192/512 图标和 iOS 触屏图标。远程安装使用受信任 HTTPS，普通 HTTP 供网页访问。无离线同步，断网时提示保存失败。静态资源从正式目录构建。参考 [Go TLS](https://pkg.go.dev/net/http#ListenAndServeTLS)、[PWA 安装条件](https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps/Guides/Making_PWAs_installable)。
- 对照 10 万行合成数据测试首屏分页、深度滚动、跨页分组、日期和项目筛选。用 EXPLAIN QUERY PLAN 检查索引。桌面覆盖 Chrome、Edge 和 Safari，移动覆盖 iOS Safari 和 Android Chrome，检查软键盘、触控、横竖屏、安全区和恢复前台。
- 用可替换时钟测跨日、跨周及跨年。临时 SQLite 验证迁移、外键、事务回滚、重复行保留和跨模块更新。正式上线前验证备份恢复。
