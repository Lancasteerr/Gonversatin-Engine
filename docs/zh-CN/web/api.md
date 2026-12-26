# Web API

本地单用户服务默认监听 `127.0.0.1:8080`。沿用聊天 CLI 的环境配置，在项目根目录运行 `go run ./cmd/web`。可用 `-port 8081` 更换端口。请使用同源代理并将上游 Host 设为本机地址。服务没有登录鉴权，请勿转发至公网。

首次运行先按[快速开始](../../../README.zh-CN.md)配置服务和数据库。已有数据库请先查看升级说明，勿重复执行迁移。服务使用与 CLI 相同的模型和存储，启动时读取配置。地址栏打开根路径不会显示聊天页面。

## 接口索引

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| GET | `/health` | 服务探活 |
| GET | `/api/settings` | 模型、时区和输入上限 |
| GET | `/api/tools` | 聊天可用工具 |
| POST | `/api/chat` | 发送首条消息或续聊 |
| GET | `/api/doll` | 获取 Violet 身份及当前会话 |
| GET | `/api/doll/{id}/messages` | 按轮读取 Violet 当前会话 |
| POST | `/api/doll/{id}/chat` | 向 Violet 发送消息 |
| POST | `/api/doll/{id}/reset` | 保留 Violet 身份，开启空白会话 |
| GET | `/api/conversations` | 会话列表 |
| GET | `/api/conversations/{id}/messages` | 按轮读取历史及工具状态 |
| GET | `/api/memory/snapshot` | 查看已发布的共享快照 |

请求和响应使用 UTF-8，成功状态码为 200。会话 ID 和消息序号用十进制字符串传输，取值为正整数，不带符号和前导零。时间戳使用 UTC 的 RFC 3339 格式。所有响应禁用缓存。

## 服务与配置

下列接口均返回 HTTP 200 和 JSON。配置内容以进程启动时读取的值为准。

- `GET /health` 返回 `{"status":"ok"}`，仅表明 HTTP 服务可达，不连接数据库或调用模型。
- `GET /api/settings` 返回模型名、时区和输入上限，例如 `{"model":"qwen4-max","timezone":"UTC","input_bytes":4096}`。上限按文本的 UTF-8 字节数计算。
- `GET /api/tools` 返回聊天工具列表，例如 `[{"name":"multiply","description":"计算两个 32 位整数的乘积。"}]`。

## Violet

应用 [迁移 0008](../../../migrations/0008_dolls.sql) 后启动 Web。服务在开始接收请求前初始化唯一的 Doll。重启沿用已有绑定，读取接口不会创建会话。所有 ID 都以正整数的十进制字符串传输。

1. 调用 `GET /api/doll`，例如得到 `{"id":"7","conversation_id":"42"}`。路径使用稳定的 Doll ID `7`，请求携带页面当前的会话 ID `42`。
2. 调用 `GET /api/doll/7/messages?conversation_id=42&limit=20`。分页和响应格式见[消息历史](#消息历史)。每次翻页都要带上同一个 `conversation_id`。
3. 向 `POST /api/doll/7/chat` 发送 `{"conversation_id":"42","text":"你好"}`。文本限制、工具调用、回复格式和断线行为与[普通聊天](#发送消息)一致。这里必须提供会话 ID。
4. 仅在用户确认重置时向 `POST /api/doll/7/reset` 发送 `{"conversation_id":"42"}`。成功时例如返回 `{"id":"7","conversation_id":"45"}`。切换到新会话，丢弃旧消息、草稿、分页游标及迟到的旧响应。

POST 请求均使用 `Content-Type: application/json`。缺少或错误格式的 ID 返回 400，未知 Doll 返回 404。会话正在执行时发送或重置返回 409。重置后使用旧会话 ID 查询、发送或重复重置也返回 409。遇到冲突或重置响应丢失时，重新获取 `GET /api/doll` 并刷新当前历史，不自动重发。

普通会话列表、历史、发送接口及聊天 CLI 均不能访问 Violet 对话。重置后，旧对话原文和短期概要仅保留在数据库中供审计，应用不提供回看和恢复入口。**重置不会清除共享长期记忆**，旧对话已提取但尚未发布的记忆仍可能进入共享快照。当前没有任务及专属配置需要清理。

## 发送消息

`POST /api/chat` 使用 `Content-Type: application/json`。省略 `conversation_id` 表示新建，续聊使用响应中的十进制字符串 ID。请求体最多 32 KiB，`text` 不能为空白或包含空字符。拒绝未知字段。

```json
{"text":"你好"}
```

成功后一次返回完整回复，HTTP 200 示例为 `{"conversation_id":"42","reply":"你好！"}`。下一轮发送 `{"conversation_id":"42","text":"继续"}`。只返回正文，不包含模型内部的记忆字段。

已开始的推理在浏览器断线后仍继续，受引擎 2 分钟超时和服务进程生命周期限制。手动刷新历史获取最新记录。首次发送时若未收到 ID，可从最近会话列表找回已写入的消息。切勿自动重发。

### 错误

业务错误返回 JSON，例如 `{"error":"会话正在执行","conversation_id":"42"}`。会话解析成功后附带其 ID。路由或同源检查拒绝的请求可能返回纯文本。

| HTTP | 含义 |
| --- | --- |
| 400 / 413 / 415 | 参数错误、输入过大或请求类型不支持 |
| 404 / 409 | 会话不存在或正在执行，后者请稍后查看历史 |
| 502 | 模型明确拒绝结构化输出或工具组合，或最终正文不符合输出协议 |
| 500 / 503 / 504 | 处理失败、中断或超时，已提交的记录仍可查看 |

## 会话列表

`GET /api/conversations?limit=20` 返回有用户消息的会话，按最后事件时间和 ID 倒序排列。标题取首次提问去除首尾常见空白后的前 48 个字符。前端按本地日期分组。

```json
{"items":[{"id":"42","title":"你好","updated_at":"2026-01-02T08:00:00Z"}],"next_cursor":"2026-01-02T08:00:00Z_42"}
```

列表和消息历史都支持 `limit`（默认 20，范围 1–50）和 `cursor`。下一页用相应接口上一页的 `next_cursor` 原样传回，缺少该字段表示已到底。空页返回 `{"items":[]}`。活动变化会影响列表顺序，续聊后请重新加载首页。

## 消息历史

`GET /api/conversations/42/messages?limit=20` 按轮向前翻页。首屏为最近的若干轮，每页从旧到新排列，上一页可直接插到当前列表前面。不存在的会话返回 404，存在但无消息的会话返回空页。

```json
{"items":[{"seq":"1","created_at":"2026-01-02T07:59:59Z","user":"你好","reply":"你好！"}]}
```

`seq` 为会话内提问序号，`created_at` 为提问时间。未写入最终回复时 `reply` 为 `null`，表示“尚无回复”，可能还在执行，也可能已中断。用户手动刷新时重新请求不带游标的最新页，不轮询。

有工具调用的轮次另带 `tools` 数组，例如 `[{"name":"multiply","status":"succeeded"}]`。状态为 `succeeded`（成功）、`failed`（失败）或 `unconfirmed`（结果未确认，含缺少回执）。无调用时省略此字段。只展示工具名和状态，发送成功后可按需读取一次最新页获取结果。

## 只读记忆

`GET /api/memory/snapshot` 直接返回已发布的共享快照节点数组，例如 `[{"id":"a","title":"项目","children":[{"id":"b","title":"客户端"}]}]`。空快照为 `[]`。节点按需包含 `content`、`time`、`status`、`last_active_at` 和 `children`。不会触发整理、返回内部游标或展示待发布记忆。

## 本地联调

在另一个 PowerShell 窗口运行以下示例。两次 POST 会调用配置的模型并创建真实对话。若只需要确认服务可用，执行前两行即可。

```powershell
$base = 'http://127.0.0.1:8080'
Invoke-RestMethod "$base/health"
Invoke-RestMethod "$base/api/settings"
Invoke-RestMethod "$base/api/tools"

# 用 UTF-8 发送中文，保留返回的会话 ID 字符串。
function Send-GonversationText([hashtable]$Message) {
    $body = [Text.Encoding]::UTF8.GetBytes(($Message | ConvertTo-Json -Compress))
    Invoke-RestMethod "$base/api/chat" -Method Post -ContentType 'application/json; charset=utf-8' -Body $body
}

$first = Send-GonversationText @{ text = '请调用 multiply 计算 17 乘以 23' }
$first
$id = $first.conversation_id
Send-GonversationText @{ conversation_id = $id; text = '刚才的结果加 9 是多少？' }

Invoke-RestMethod "$base/api/conversations"
$history = "$base/api/conversations/$id/messages"
$latest = Invoke-RestMethod "${history}?limit=1"
$latest.items
if ($latest.next_cursor) {
    $cursor = [Uri]::EscapeDataString($latest.next_cursor)
    (Invoke-RestMethod "${history}?limit=1&cursor=$cursor").items
}
Invoke-RestMethod "$base/api/memory/snapshot"
```

首轮结果应为 391，续聊为 400。如果模型实际调用了工具，首轮历史会包含 `multiply` 和执行状态。刷新时使用不带游标的地址。首轮请求断开后如果尚未看到会话，等待消息提交后再手动刷新列表。

### 自动测试

`go test -count=1 ./...` 会运行常规测试。设置独立测试库的 `GONVERSATIN_TEST_DATABASE_URL` 后，还会在临时 schema 中验证断线落库、会话互斥、超时释放、工具历史、快照和跨入口续聊。测试使用模拟模型，不调用线上服务。
