# Gonversation Web

React 单用户客户端。代码和依赖在 `fronted/`，本地 Gin 接口与 CLI 共用引擎和数据库。界面保留英文，支持中文输入、Markdown 和代码复制。

## 本地启动

开发环境使用 Node.js 24 和 npm。先按[项目快速开始](../README.zh-CN.md)配置 Go、PostgreSQL、模型与必要的数据库迁移。模型密钥只交给 Go 进程。

在仓库根目录打开两个 PowerShell 窗口。第一个窗口运行后端。

```powershell
go run ./cmd/web
```

第二个窗口运行前端。首次安装或依赖变化时执行 `npm ci`。

```powershell
Set-Location fronted
npm ci
npm run dev
```

打开 Vite 输出的本机地址，通常为 [http://127.0.0.1:5173](http://127.0.0.1:5173)。Vite 将 `/api` 和 `/health` 原路径代理给 `127.0.0.1:8080`。自定义后端端口时，在启动 Vite 前设置 `$env:GONVERSATION_PROXY='http://127.0.0.1:8081'`。本机服务没有账号鉴权，请保持回环监听。

## 使用约定

- `/` 打开新对话，首条消息成功后替换为 `/chat/:id`。可以同时在多个会话中等待回复。草稿按会话保存在当前标签页。Enter 发送，Shift + Enter 换行，输入限制按 UTF-8 字节计算。
- 从侧栏进入 `/violet` 继续和 Violet 对话。普通对话使用 Assistant 署名，Violet 的草稿和消息独立于普通历史。右上角的回转箭头会先请求确认，重置后旧对话无法在应用内恢复，共享长期记忆保留。
- 向上滚动查看更早的消息，向下滚动侧栏加载更多会话。断线后推理可能继续，先手动刷新查看结果。首次发送还没收到 ID 时，从最近会话找回记录，避免重复提交。
- `/memory` 仅查看已发布的共享快照。刷新不会触发记忆整理。`/tools` 展示工具目录。`/settings` 可选浅色、深色和跟随系统，模型、时区和输入上限为只读。Engine connected 只表示 Web 服务可达。
- 优先支持桌面和平板，手机提供基本导航与对话。Vite 开发和预览服务器均支持刷新独立页面。若更换托管方式，应保留接口代理，将其他页面路径回退到 `index.html`。

## 验证

在 `fronted/` 内执行下列命令。浏览器测试使用构建后的预览服务器和固定响应，不调用线上模型。更新页面后应重新构建。

```powershell
npm test
npm run build
# Windows 已安装 Edge 时直接指定浏览器。
$env:PW_CHANNEL='msedge'
npm run test:e2e
```

使用 Playwright 自带 Chromium 时，省略 `PW_CHANNEL` 并先运行 `node node_modules/playwright/cli.js install chromium`。可选环境变量 `PREVIEW_DIR` 指定对照截图目录。运行 `npm run preview` 可单独检查构建产物。

真实联调需启动 Gin 并使用可用的数据库和模型。可按 [Web API 说明](../docs/zh-CN/web/api.md)验证首发、续聊和工具记录，刷新后检查同一会话的历史。真实发送会写入数据库并调用配置的模型。
