# 健身 MCP

Web、JSON API 和 MCP 共用同一个 Go 进程、监听地址和 SQLite 文件。启动原服务即可。仅在受信的 Tailscale 私网或本机使用。服务没有应用层登录或 Token，允许连接的设备和进程有读写权限。将主机防火墙和 Tailscale 访问策略限制到自己的设备，监听实际的 Tailscale IP，勿向公网发布。使用原生客户端的 Streamable HTTP 连接 `/mcp`。服务拒绝带浏览器 Origin 的 MCP 请求。不要在前面放置允许公网流量的反向代理。

## 配置

以下 `100.x.y.z` 替换为服务器的 Tailscale 地址。Skill 与 MCP 连接分别配置，二者无需共用客户端进程。将 [workout-assistant](../.agents/skills/workout-assistant/SKILL.md) 整个目录复制到客户端所在系统的 `~/.agents/skills/` 可跨项目使用。

Codex 用户配置示例，详见 [配置说明](https://developers.openai.com/codex/config-reference/)。

```toml
[mcp_servers.scaffold]
url = "http://100.x.y.z:8080/mcp"
default_tools_approval_mode = "prompt"
```

DeepSeek Harness 可在相应 profile 的插件列表中增加 [MCP Client](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/mcp/mcp-client/README.md)。合并配置时保留其他插件。

```yaml
- id: mcp-scaffold
  name: '@deepseek-ai/dsh-mcp-client'
  config:
    serverName: scaffold
    transport: streamable-http
    url: http://100.x.y.z:8080/mcp
```

启用后先调用 `list_workout_categories` 确认连通。若调用云端模型，发给模型的训练记录会离开私网。按需查询，不要把真实数据、私钥、客户端配置或数据库提交到仓库。

## 业务约定

| 工具 | 行为 |
| --- | --- |
| list_workout_categories | 分类和北京时间凌晨四点换日的 today |
| list_workouts | 训练日期范围、分类、分页摘要 |
| get_workout | 训练及动作、组的 ID、内容与整体 version |
| list_exercises | 名称关键词、分类、次数及最近日期 |
| get_exercise_history | 按确切名称、训练日期查询每次动作的组 |
| create_workout | 原子创建已完成的关联事项和训练，可带任意动作及分组，也可先建空训练 |
| append_exercise / append_sets | 在已有训练或动作下追加，不合并同名记录 |
| update_workout | 局部修改标题、备注、训练日和手填分钟数，事项日期保持独立 |
| update_exercise | 局部修改动作和归属于该动作的指定组，无删除或替换整棵树的操作 |

写入需要唯一 request_id。用 dry_run 预览时整个事务回滚，预览 ID 不可复用。实际请求超时后原样重试，已提交的相同请求返回原收据，复用 ID 改参数会拒绝。修改需先读取 version，Web 和其他 Agent 对事项、动作或组的更新都会使版本失效。升级 v2 时自动创建数据库备份和 workout_requests 表，保存请求标识、摘要和提交收据。旧版程序不能直接打开 v2 数据库。
