# 健身 Agent 接入

Web、JSON API 和 MCP 共用同一个 Go 进程、监听地址和 SQLite 文件。启动原服务即可。仅在受信的 Tailscale 私网或本机使用。服务没有应用层登录或 Token，允许连接的设备和进程有读写权限。将主机防火墙和 Tailscale 访问策略限制到自己的设备，监听实际的 Tailscale IP，勿向公网发布。使用原生客户端的 Streamable HTTP 连接 `/mcp`。MCP 和 Agent HTTP 接口都拒绝带浏览器 Origin 的请求。不要在前面放置允许公网流量的反向代理。

## 选择接入方式

以下 `100.x.y.z` 替换为服务器的 Tailscale 地址。Skill 与 MCP 连接分别配置，二者无需共用客户端进程。将 [workout-assistant](../.agents/skills/workout-assistant/SKILL.md) 整个目录复制到客户端所在系统的 `~/.agents/skills/` 可跨项目使用。

### 通过 curl 使用 HTTP 接口

适用于能执行 Shell 且可访问内网的 Agent，无需注册 MCP。将服务根地址单独写到当前用户的 `~/.scaffold/url`，仅一行，例如 `http://100.x.y.z:8080`。Windows 和 WSL 各有自己的用户目录。临时连接可设置 `SCAFFOLD_URL` 覆盖文件配置。地址不带 `/mcp`。请先用只读查询验证地址，避免把私人数据发给错误的服务器。

每个工具对应 `POST /api/agent/{工具名}`，请求为 UTF-8 编码的 JSON 对象，最大 1 MiB。直接提交与 MCP 相同的参数，无需 JSON-RPC 封装。以在 Bash 中列出最近三次训练为例。

```sh
url=$(cat "$HOME/.scaffold/url")
curl -q --noproxy '*' -sS --connect-timeout 5 --max-time 30 \
  -H 'Content-Type: application/json' --data-binary '{"limit":3}' \
  "$url/api/agent/list_workouts"
```

成功返回 200 和工具结果。失败时查看响应状态和 JSON 中的 `code`、`message`。422 表示参数有误，409 表示版本或请求 ID 冲突。参考[脚本用法和参数](../.agents/skills/workout-assistant/references/cli.md)处理不同系统的引号和编码。请求超时时保留原始参数与 `request_id`，即使切换到 MCP 也不要换 ID。遇到权限拒绝时停止操作。

### 通过 MCP 使用工具

支持 MCP 的客户端可以只注册服务。Skill 另行提供动作别名、训练记录约定与调用步骤。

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
