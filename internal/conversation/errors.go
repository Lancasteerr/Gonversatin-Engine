package conversation

import "errors"

// ErrSchemaUnsupported 仅表示服务端明确拒绝输出约束，区别于某次生成结果格式错误。
var ErrSchemaUnsupported = errors.New("当前模型不支持所请求的结构化输出或工具组合")
