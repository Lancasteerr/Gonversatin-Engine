# Agent 运行循环

[文档目录](../README.md) · [English](../../en/runtime/agent-loop.md)

`chat` 为新对话创建会话，或通过 `--conversation` 打开已有会话。Runtime 校验输入，获取该会话的运行锁，再为本轮创建 `WorkingContext`。

## 一次乘法调用

输入“请调用 multiply 计算 17 × 23”。下面展示模型先调用工具、再给出答案的一次运行。

```mermaid
sequenceDiagram
    participant R as Runtime
    participant W as WorkingContext
    participant M as Qwen
    participant T as Registry
    R->>W: Append(user)
    R->>W: Prepare()
    R->>M: Complete(request)
    M-->>R: multiply(a=17, b=23)
    R->>W: Append(assistant_tool_calls)
    R->>T: Execute(call)
    T-->>R: {"product":391}
    R->>W: Append(tool_receipt)
    R->>W: Prepare()
    R->>M: Complete(request)
    M-->>R: {"Reply":"17 × 23 = 391","Memories":[]}
    R->>W: Finish(Reply, Memories)
```

第一次 `Prepare` 组装当前问题、可用工具和本轮的输出 Schema。每次请求在选择历史前计算 Schema 的输入开销。第二次还包含模型发出的调用和工具返回的 `391`。模型可以继续请求工具，也可以直接回复。Runtime 在最终回复提交后将文本返回给 CLI，并在退出本轮时释放会话锁。

## 模型兼容性检查

所有任务都通过 `response_format.type=json_schema` 和 `strict=true` 指定最终正文结构。Chat 和 DreamRun 同时发送工具定义及 `tool_choice=auto`。收到 `tool_calls` 时执行原有工具流程，收到 `stop` 时才校验正文。

线上兼容性测试使用合成数据，会调用真实模型并产生费用。配置好聊天模型后，将 `GONVERSATIN_TEST_DATABASE_URL` 指向独立测试库。单独执行以下检查。

```powershell
$env:GONVERSATIN_TEST_QWEN = "1"
try { go test -count=1 -run '^TestQwenCompatibility$' -v ./internal/chat }
finally { Remove-Item Env:GONVERSATIN_TEST_QWEN }
```

手动检查时也应使用独立测试库和合成数据。先发送问候，再要求调用乘法工具，核对工具调用记录和回执后的最终正文。随后测试逐轮概要以及编辑快照后的完成信号。HTTP 200 不能证明模型遵守协议。若工具调用被跳过、输出出现代码围栏或供应商拒绝组合参数，请暂停上线并核对模型兼容性。引擎不会移除 Schema 或另调模型修复正文。

## 最终输出

CLI 和 Web 从 `RunChat` 入口启用记忆采集。权限由入口决定，未授权来源默认禁采。聊天协议 `chat_final` 要求在同一次最终推理中生成 `Reply` 和字符串数组 `Memories`。仅回复正文进入聊天历史和 stdout。空数组表示没有新记忆。若可提取有效回复，但记忆字段缺失或有不合规项，则保留回复、跳过整批记忆并在 CLI 的 stderr 或 Web 服务日志中报告异常。出现未知字段、重复 `Reply`、无法解析的回复或截断时终止，避免暴露内部数据。工具不会自动重跑。

## 停止条件

CLI 给一轮运行 2 分钟，最多调用主模型 8 次。最后一步若仍返回有效工具请求，Runtime 保存请求后返回 `ErrStepLimit`，跳过执行。模型调用或消息提交失败也会结束本轮。

延伸阅读 · [工具执行](tool-execution.md) · [工作上下文](../context/working-context.md)

源码 · [internal/runtime/run.go](../../../internal/runtime/run.go) · [cmd/chat/main.go](../../../cmd/chat/main.go)
