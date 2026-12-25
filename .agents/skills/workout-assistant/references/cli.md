# 从命令行调用 Scaffold

环境变量 `SCAFFOLD_URL` 优先，其次读取当前系统用户目录的 `~/.scaffold/url`。内容是受信的内网服务根地址，格式为 `http://主机:端口`，不要加 `/api` 或 `/mcp`。配置缺失时请用户提供地址，不使用训练记录、网页或模型猜测的 URL。脚本通过 curl 直接连接，忽略 curlrc 和代理，不自动跟随重定向或重试。运行环境必须能访问服务所在的 Tailscale 网络。

## 用法

以下示例假设使用安装在用户目录的 Skill。使用其他安装位置时，以实际加载的 SKILL.md 所在目录为准。

### Windows PowerShell

使用 Windows 本地副本，避免从 WSL 网络路径运行脚本。需能运行 PowerShell 和 `curl.exe`，无需 Python。

```powershell
$script = "$HOME/.agents/skills/workout-assistant/scripts/workout.ps1"
& $script doctor
& $script list_workouts -Body @{ limit = 3 }
& $script get_workout -Body @{ workout_id = 11 }
& $script create_workout -Body @{ name = '练背'; request_id = [guid]::NewGuid().ToString(); dry_run = $true }
```

复杂对象也可用 `-File` 传本地 UTF-8 JSON 文件，或将 JSON 字符串直接传给 `-Body`。PowerShell 数组用 `@(...)`，即使只有一个元素也保留数组。若当前环境只允许直接运行 curl，可在权限允许范围内用以下只读请求检查连通性，无需改执行策略。

```powershell
$url = $env:SCAFFOLD_URL
if (!$url) { $url = (Get-Content -Raw -Encoding UTF8 -LiteralPath "$HOME/.scaffold/url").Trim() }
curl.exe -q -sS --noproxy '*' --connect-timeout 5 --max-time 30 -H 'Content-Type: application/json' --data-binary '{}' -w '\n%{http_code}' "$url/api/agent/list_workout_categories"
```

### Linux 和 WSL

使用 Python 3 标准库和 curl。

```bash
script="$HOME/.agents/skills/workout-assistant/scripts/workout.py"
python3 "$script" doctor
python3 "$script" list_workouts --json '{"limit":3}'
python3 "$script" get_workout --json '{"workout_id":11}'
python3 "$script" create_workout --file - <<'JSON'
{"name":"练背","request_id":"example-preview","dry_run":true}
JSON
```

用 `--file 路径` 读取 UTF-8 JSON 文件，或像上例一样使用 `--file -` 从标准输入读取。避免在命令行参数中包含个人备注。勿将输入文件、输出或配置提交到 Git。

## 参数

两个脚本均向 `POST /api/agent/{工具名}` 发送单个 JSON 对象，直接输出 JSON 结果。`doctor` 只调用 `list_workout_categories`。以下 ID 均用整数，日期为 `YYYY-MM-DD`。示例中的实体 ID 需替换为查询结果。

| 工具 | 参数 |
| --- | --- |
| list_workout_categories | 空对象 |
| list_workouts | 可选 start_date、end_date、category_ids 整数数组、limit、offset |
| get_workout | workout_id |
| list_exercises | 可选 query、limit、offset |
| get_exercise_history | exercise_name 必填，可选 start_date、end_date、limit、offset |
| create_workout | name 必填，可选 training_date、actual_minutes、note、exercises 动作数组 |
| append_exercise | workout_id、exercise 动作对象 |
| append_sets | workout_id、exercise_id、sets 新增组数组 |
| update_workout | workout_id、version 和要变更的 name、training_date、actual_minutes、clear_actual_minutes、note 中至少一项 |
| update_exercise | workout_id、exercise_id、version 和要变更的 name、category_id、note、sets 中至少一项 |

- 分页默认 limit 为 20，范围 1 至 100，offset 从 0 开始。
- 新增动作对象含 name、category_id，可选 note、sets。新增组对象含 weight，可选 reps、note，三个值均为字符串。修改已有组时每个对象必须带 set_id 和要改的字段。参见 [合成示例](examples.md)。
- 后五个写工具均须另传唯一的 `request_id` 字符串，预览需显式传布尔值 `dry_run: true`。脚本不会自动生成 ID。实际写入前生成并保留 UUID 和原参数，跨 MCP 与 HTTP 也共用同一 ID。
- HTTP 409 时先检查版本或请求 ID 冲突。若写入超时或返回内容无法验证，不能认定未写入，只能用同一 ID 和原参数重试一次。仍不确定就读取现状，明确报告待确认，停止写入。
