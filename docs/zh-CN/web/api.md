# Web API

本地单用户服务默认监听 `127.0.0.1:8080`。沿用聊天 CLI 的环境配置，在项目根目录运行 `go run ./cmd/web`。可用 `-port 8081` 更换端口。请使用同源代理并将上游 Host 设为本机地址。服务没有登录鉴权，请勿转发至公网。

## 服务与配置

下列接口均返回 HTTP 200 和 JSON。配置内容以进程启动时读取的值为准。

- `GET /health` 返回 `{"status":"ok"}`，仅表明 HTTP 服务可达，不连接数据库或调用模型。
- `GET /api/settings` 返回模型名、时区和输入上限，例如 `{"model":"qwen4-max","timezone":"UTC","input_bytes":4096}`。上限按文本的 UTF-8 字节数计算。
- `GET /api/tools` 返回聊天工具列表，例如 `[{"name":"multiply","description":"计算两个 32 位整数的乘积。"}]`。
