# Chat Compatiable 详细实施方案

## 1. 项目目标

Chat Compatiable 是一个面向 Codex App 的 OpenAI Responses API 兼容代理。它对外暴露 OpenAI 新的 Responses 风格接口，对内转发到仍使用 Chat Completions 风格接口的上游 LLM Provider，例如 DeepSeek、OpenAI-compatible 私有网关或其他兼容 `/v1/chat/completions` 的服务。

核心目标：

- 让 Codex App 能通过 Responses API 形态调用 DeepSeek 这类旧式 Chat Completions Provider。
- 尽量保持 OpenAI Responses API 的响应结构、SSE streaming 事件和错误语义。
- 提供一个 Vue 3 配置后台，管理 Provider、模型映射、能力开关、测试请求和日志。
- 使用 Go 编写后端，保持单二进制部署能力，便于本地运行和后续容器化。

非目标：

- MVP 阶段不实现 OpenAI 内置工具，例如 web search、file search、computer use、code interpreter。
- MVP 阶段不实现完整多模态能力，只保留文本输入输出和可降级的结构化内容处理。
- MVP 阶段不追求 100% 覆盖 Responses API 全部字段，而是优先覆盖 Codex App 接入所需路径。

## 2. 官方文档结论

依据 OpenAI 官方迁移文档：

- 新项目推荐使用 Responses API。
- Chat Completions 的 `messages` 在 Responses API 中变为 `input`、`instructions` 和 typed items。
- Chat Completions 的返回值 `choices[].message` 在 Responses API 中变为 `output[]` item。
- Responses API 中 tool call 和 tool output 是两类不同 item，通过 `call_id` 关联。
- 结构化输出从 `response_format` 迁移到 `text.format`。
- Streaming 从 Chat Completions 的 data-only SSE chunk 迁移为 Responses API 的语义化 SSE event，例如 `response.created`、`response.output_text.delta`、`response.completed` 和 `error`。

参考文档：

- OpenAI Responses 迁移指南：`https://developers.openai.com/api/docs/guides/migrate-to-responses`
- OpenAI Streaming 指南：`https://developers.openai.com/api/docs/guides/streaming-responses`

## 3. 总体架构

请求链路：

```text
Codex App
  -> POST /v1/responses
  -> Go Proxy: Responses request 转 Chat Completions request
  -> Upstream Provider: /v1/chat/completions
  -> Go Proxy: Chat Completions response 转 Responses response
  -> Codex App
```

管理链路：

```text
Browser
  -> Vue 3 Admin
  -> Go Admin API
  -> SQLite / Config Store
```

后端职责：

- 暴露 Responses API 兼容接口。
- 解析、校验并转换请求。
- 按模型映射选择上游 Provider。
- 处理非流式响应和流式响应。
- 存储 response state、请求日志和配置。
- 为前端后台提供管理 API。

前端职责：

- 管理 Provider 配置。
- 管理模型映射。
- 管理 capability 和降级策略。
- 提供请求测试面板。
- 展示健康状态和请求日志。

## 4. 技术选型

### 4.1 后端

- 语言：Go
- HTTP 框架：标准库 `net/http` 或 Chi
- 配置：YAML + SQLite 持久化，运行时可热加载
- 数据库：SQLite
- 日志：结构化日志，优先 `log/slog`
- SSE：自实现 ResponseWriter flush，避免过重依赖
- 测试：Go 原生 testing + httptest

建议优先使用 Go 标准库和小型依赖。该项目本质是协议转换代理，不需要复杂框架。

### 4.2 前端

- Vue 3
- Vite
- TypeScript
- Pinia
- Vue Router
- UI 组件：优先选择 Naive UI 或 Element Plus，也可以先用轻量自定义样式

界面定位是本地配置后台，强调清晰、密集、可扫描，不做营销式首页。

## 5. 目录结构

建议项目结构：

```text
cmd/server/main.go
internal/api/
internal/api/middleware.go
internal/api/responses_handler.go
internal/api/models_handler.go
internal/api/sse.go
internal/admin/
internal/admin/handlers.go
internal/chatcompat/
internal/chatcompat/types.go
internal/config/
internal/config/config.go
internal/convert/
internal/convert/request.go
internal/convert/response.go
internal/convert/stream.go
internal/provider/
internal/provider/client.go
internal/provider/router.go
internal/responses/
internal/responses/types.go
internal/store/
internal/store/sqlite.go
internal/store/migrations.go
web/
web/src/
specs/
specs/chat-compatiable.md
```

包职责：

- `internal/responses`：Responses API 请求、响应、stream event 类型。
- `internal/chatcompat`：Chat Completions API 请求、响应、stream chunk 类型。
- `internal/convert`：双向转换逻辑，是项目核心。
- `internal/provider`：上游 Provider client、鉴权、超时、重试、路由。
- `internal/store`：SQLite 持久化，保存配置、日志和 response state。
- `internal/api`：对外 OpenAI-compatible API。
- `internal/admin`：后台管理 API。

## 6. 对外 API 设计

### 6.1 OpenAI-compatible API

MVP 必须实现：

```text
GET  /v1/models
POST /v1/responses
```

建议第二阶段实现：

```text
GET  /v1/responses/{response_id}
POST /v1/responses/{response_id}/cancel
POST /v1/chat/completions
```

`/v1/chat/completions` 可作为调试和兼容入口，不是 Codex 接入的核心路径。

### 6.2 Admin API

```text
GET    /admin/api/health
GET    /admin/api/providers
POST   /admin/api/providers
GET    /admin/api/providers/{id}
PUT    /admin/api/providers/{id}
DELETE /admin/api/providers/{id}

GET    /admin/api/models
POST   /admin/api/models
PUT    /admin/api/models/{id}
DELETE /admin/api/models/{id}

GET    /admin/api/capabilities
PUT    /admin/api/capabilities

POST   /admin/api/test-completion
GET    /admin/api/logs
GET    /admin/api/logs/{id}
```

后台 API 默认只监听本地地址。若开放到局域网，需要启用管理密码或 token。

## 7. 配置模型

Provider 配置：

```yaml
providers:
  - id: deepseek
    name: DeepSeek
    base_url: https://api.deepseek.com
    api_key_env: DEEPSEEK_API_KEY
    default_headers: {}
    timeout_seconds: 120
    supports_stream: true
    supports_tools: true
    supports_json_schema: false
```

模型映射：

```yaml
models:
  - public_name: codex-deepseek
    provider_id: deepseek
    upstream_model: deepseek-chat
    enabled: true
    capabilities:
      text: true
      stream: true
      tools: true
      json_schema: false
      reasoning: false
```

降级策略：

```yaml
compatibility:
  unsupported_tool_policy: error
  unsupported_json_schema_policy: error
  instructions_role: system
  store_responses: true
  expose_upstream_model_name: false
```

策略说明：

- `unsupported_tool_policy`：遇到内置工具时 `error` 或 `ignore`。
- `unsupported_json_schema_policy`：上游不支持 JSON schema 时 `error` 或 `prompt_hint`。
- `instructions_role`：将 Responses `instructions` 转成 `system` 或 `developer`，上游不支持 developer 时统一降为 system。
- `expose_upstream_model_name`：是否在对外响应中暴露真实上游模型名，默认关闭。

## 8. 请求转换设计

### 8.1 基础文本

Responses 请求：

```json
{
  "model": "codex-deepseek",
  "instructions": "You are helpful.",
  "input": "Hello",
  "stream": false
}
```

转换为 Chat Completions 请求：

```json
{
  "model": "deepseek-chat",
  "messages": [
    {"role": "system", "content": "You are helpful."},
    {"role": "user", "content": "Hello"}
  ],
  "stream": false
}
```

### 8.2 Input item 转换

Responses `input` 支持字符串和数组。转换规则：

- `input: string` -> `messages[]` 中追加一条 user 消息。
- `input[].type == "message"` -> 转为对应 role 的 chat message。
- `content[].type == "input_text"` -> 合并为文本 content。
- `content[].type == "input_image"` -> MVP 阶段返回 unsupported multimodal error，后续按上游能力扩展。
- `type == "function_call_output"` -> 转成 Chat Completions 的 tool message。

### 8.3 Instructions

`instructions` 转成第一条 system message。若输入中已有 system/developer message：

1. `instructions` 放在最前。
2. 原有 system/developer message 按顺序追加。
3. 上游只支持 `system/user/assistant/tool` 时，developer 降级为 system。

### 8.4 参数映射

| Responses 字段 | Chat Completions 字段 | 说明 |
| --- | --- | --- |
| `model` | `model` | 通过模型映射转为上游模型 |
| `input` | `messages` | 核心结构转换 |
| `instructions` | `messages[0].content` | 转 system/developer |
| `stream` | `stream` | 直接映射 |
| `max_output_tokens` | `max_tokens` | 名称转换 |
| `temperature` | `temperature` | 直接映射 |
| `top_p` | `top_p` | 直接映射 |
| `tools` | `tools` | function schema 结构转换 |
| `tool_choice` | `tool_choice` | 尽量映射，复杂类型需降级 |
| `text.format` | `response_format` | 取决于上游支持 |
| `reasoning` | 无稳定等价字段 | 默认忽略或报错，由策略决定 |
| `parallel_tool_calls` | `parallel_tool_calls` | 上游支持才透传 |

### 8.5 Tool 转换

Responses function tool：

```json
{
  "type": "function",
  "name": "get_weather",
  "description": "Get weather",
  "parameters": {
    "type": "object",
    "properties": {
      "location": {"type": "string"}
    },
    "required": ["location"]
  }
}
```

转换为 Chat Completions tool：

```json
{
  "type": "function",
  "function": {
    "name": "get_weather",
    "description": "Get weather",
    "parameters": {
      "type": "object",
      "properties": {
        "location": {"type": "string"}
      },
      "required": ["location"]
    }
  }
}
```

不支持的 Responses 内置工具：

- `web_search`
- `file_search`
- `computer_use`
- `code_interpreter`
- MCP/connectors 类工具

MVP 阶段统一返回 `unsupported_tool` 错误。

## 9. 响应转换设计

### 9.1 非流式文本响应

上游 Chat Completions 响应：

```json
{
  "id": "chatcmpl_xxx",
  "object": "chat.completion",
  "created": 1710000000,
  "model": "deepseek-chat",
  "choices": [
    {
      "index": 0,
      "message": {
        "role": "assistant",
        "content": "Hello"
      },
      "finish_reason": "stop"
    }
  ],
  "usage": {
    "prompt_tokens": 10,
    "completion_tokens": 5,
    "total_tokens": 15
  }
}
```

转换为 Responses 响应：

```json
{
  "id": "resp_xxx",
  "object": "response",
  "created_at": 1710000000,
  "status": "completed",
  "model": "codex-deepseek",
  "output": [
    {
      "id": "msg_xxx",
      "type": "message",
      "status": "completed",
      "role": "assistant",
      "content": [
        {
          "type": "output_text",
          "text": "Hello",
          "annotations": []
        }
      ]
    }
  ],
  "usage": {
    "input_tokens": 10,
    "output_tokens": 5,
    "total_tokens": 15
  }
}
```

### 9.2 Tool call 响应

Chat Completions `message.tool_calls[]` 转为 Responses `output[]` 中的 `function_call` item。

关键映射：

- `tool_calls[].id` -> `call_id`
- `tool_calls[].function.name` -> `name`
- `tool_calls[].function.arguments` -> `arguments`
- `finish_reason == "tool_calls"` -> Responses status 仍为 `completed`，但 output 包含待执行 function_call

### 9.3 Usage 映射

| Chat Completions usage | Responses usage |
| --- | --- |
| `prompt_tokens` | `input_tokens` |
| `completion_tokens` | `output_tokens` |
| `total_tokens` | `total_tokens` |

上游缺失 usage 时，usage 字段可省略或填 0。默认省略更安全。

## 10. Streaming 设计

### 10.1 基础流程

当 Responses 请求设置 `stream: true`：

1. Proxy 向上游发送 Chat Completions streaming 请求。
2. Proxy 立即向客户端输出 `response.created`。
3. 第一次收到文本 delta 前输出 `response.output_item.added` 和 `response.content_part.added`。
4. 每个上游 `choices[].delta.content` 转成 `response.output_text.delta`。
5. 结束时输出 `response.output_text.done`、`response.content_part.done`、`response.output_item.done` 和 `response.completed`。
6. 发生错误时输出 `error` event，并关闭连接。

### 10.2 SSE 示例

```text
event: response.created
data: {"type":"response.created","response":{"id":"resp_xxx","status":"in_progress"}}

event: response.output_item.added
data: {"type":"response.output_item.added","output_index":0,"item":{"type":"message","role":"assistant"}}

event: response.content_part.added
data: {"type":"response.content_part.added","output_index":0,"content_index":0,"part":{"type":"output_text","text":""}}

event: response.output_text.delta
data: {"type":"response.output_text.delta","output_index":0,"content_index":0,"delta":"Hel"}

event: response.output_text.delta
data: {"type":"response.output_text.delta","output_index":0,"content_index":0,"delta":"lo"}

event: response.completed
data: {"type":"response.completed","response":{"id":"resp_xxx","status":"completed"}}
```

### 10.3 Streaming tool call

第二阶段支持：

- 上游 `delta.tool_calls[].function.arguments` -> `response.function_call_arguments.delta`
- 参数完成后输出 `response.function_call_arguments.done`
- 需要缓存每个 tool call 的 partial arguments，完成时生成完整 function_call item

MVP 可先支持非流式 tool call，streaming tool call 作为独立验收项。

## 11. Conversation State 设计

Responses API 支持 `previous_response_id`。由于上游 Chat Completions 通常是无状态接口，Proxy 需要本地维护 response state。

SQLite 表：

```sql
CREATE TABLE responses (
  id TEXT PRIMARY KEY,
  model TEXT NOT NULL,
  provider_id TEXT NOT NULL,
  upstream_model TEXT NOT NULL,
  request_json TEXT NOT NULL,
  response_json TEXT,
  output_items_json TEXT,
  status TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  completed_at INTEGER
);
```

处理规则：

- 若请求包含 `previous_response_id`，从 store 查找历史 response。
- 将历史 input/output 转回 Chat Completions messages 后再追加新 input。
- 如果找不到历史 response，返回 `invalid_request_error`。
- 默认开启 state store，可通过配置关闭。关闭时遇到 `previous_response_id` 直接报错。

## 12. 错误处理

对外错误格式尽量兼容 OpenAI：

```json
{
  "error": {
    "message": "Unsupported tool type: web_search",
    "type": "invalid_request_error",
    "param": "tools",
    "code": "unsupported_tool"
  }
}
```

错误分类：

- `invalid_request_error`：请求字段不合法、模型不存在、工具不支持。
- `authentication_error`：Provider API key 缺失或上游 401。
- `rate_limit_error`：上游 429。
- `server_error`：上游 5xx 或 proxy 内部错误。
- `timeout_error`：上游超时。

上游错误需要保存原始摘要到日志，但默认不要把 API key、完整 headers 或敏感 prompt 泄露到前端。

## 13. 安全设计

- Admin 后台默认只监听 `127.0.0.1`。
- API key 支持从环境变量读取，推荐优先使用 `api_key_env`。
- 若需要数据库保存 API key，至少使用本地 master key 加密。
- 请求日志默认记录元数据，不记录完整 prompt；可通过配置打开 debug 记录。
- 对外 `/v1/*` 可配置 bearer token，避免本机其他程序误用。
- 后台页面禁止显示完整 API key，只显示尾号。

## 14. Vue 3 配置后台

页面结构：

```text
Dashboard
Providers
Models
Capabilities
Test Console
Request Logs
Settings
```

### 14.1 Dashboard

展示：

- 当前服务地址
- 已启用 Provider 数量
- 已启用模型数量
- 最近请求成功率
- 最近错误摘要

### 14.2 Providers

字段：

- 名称
- Provider ID
- Base URL
- API key 来源
- 默认 headers
- 超时时间
- 能力标记：stream、tools、json schema

操作：

- 新增
- 编辑
- 禁用
- 测试连接

### 14.3 Models

字段：

- 对外模型名
- Provider
- 上游模型名
- 启用状态
- 能力覆盖

操作：

- 新增映射
- 编辑映射
- 禁用映射
- 快速测试

### 14.4 Capabilities

配置：

- 不支持 tool 时的策略
- 不支持 JSON schema 时的策略
- instructions role 策略
- 是否存储 responses state
- 是否暴露上游模型名

### 14.5 Test Console

功能：

- 选择 public model
- 输入 system instructions
- 输入 user prompt
- 开关 stream
- 开关 tools 测试
- 展示 Responses 输出
- 展示上游 Chat Completions 原始摘要
- 展示耗时和 token usage

### 14.6 Request Logs

展示：

- 时间
- request id / response id
- model
- provider
- stream
- 状态码
- 耗时
- 错误 code

详情页展示脱敏后的请求和响应摘要。

## 15. 测试策略

### 15.1 单元测试

重点覆盖：

- `ResponsesRequest -> ChatCompletionRequest`
- `ChatCompletionResponse -> ResponsesResponse`
- text.format 到 response_format 的转换
- tools schema 双向转换
- unsupported tool 错误
- usage 映射
- previous_response_id state 拼接

### 15.2 集成测试

使用 `httptest` 模拟上游 Provider：

- 非流式文本成功
- 非流式 tool call 成功
- 流式文本成功
- 上游 401、429、500 转换
- 上游 SSE 中断
- 超时取消

### 15.3 Codex App 手工验收

验收项：

- Codex App 能列出模型。
- Codex App 能发送普通文本请求。
- Codex App 能看到 streaming 输出。
- Codex App 遇到 unsupported tool 时能收到清晰错误。
- DeepSeek 等 provider 的 API key 配置可通过后台完成。

## 16. 里程碑

### Milestone 1：项目骨架

- 初始化 Go module。
- 初始化 Vue 3 web。
- 建立目录结构。
- 增加基础配置加载。
- 实现 health endpoint。

### Milestone 2：基础 Responses 代理

- 实现 `/v1/models`。
- 实现非流式 `/v1/responses`。
- 实现 DeepSeek Provider client。
- 实现基础 request/response 转换。
- 增加单元测试。

### Milestone 3：Streaming

- 实现 Chat Completions SSE parser。
- 实现 Responses SSE writer。
- 支持文本 delta 事件转换。
- 增加上游中断和错误测试。

### Milestone 4：Tool Calling

- 实现 function tool schema 转换。
- 实现非流式 tool call 响应转换。
- 支持 tool output 输入转换。
- 明确处理 unsupported built-in tools。

### Milestone 5：Admin 后台

- Provider 管理。
- 模型映射管理。
- 能力策略管理。
- Test Console。
- Request Logs。

### Milestone 6：Codex App 兼容打磨

- 对接 Codex App 实测。
- 补齐必要字段。
- 修复 streaming event 兼容问题。
- 加入部署文档和示例配置。

## 17. MVP 验收标准

MVP 完成时应满足：

- 本地启动一个 Go 服务。
- Codex App 指向该服务后可看到配置的模型。
- Codex App 通过 `/v1/responses` 发起普通文本请求并得到 Responses 风格响应。
- Codex App 通过 `stream: true` 得到 Responses 风格 streaming 事件。
- DeepSeek Provider 可通过配置后台或配置文件接入。
- 不支持的 Responses 能力返回明确错误，而不是静默失败。
- 关键转换逻辑有单元测试覆盖。

## 18. 后续扩展

可选扩展：

- 支持多个 Provider 按模型路由。
- 支持 Provider failover。
- 支持 Anthropic 等非 Chat Completions provider 的适配层。
- 支持 prompt/cache/log 数据导出。
- 支持完整 streaming tool call。
- 支持多模态输入降级或透传。
- 支持 Docker 镜像和 systemd launchd 安装脚本。

## 19. 开发原则

- 转换逻辑必须集中在 `internal/convert`，避免散落在 handler 中。
- 对外 OpenAI-compatible 类型和上游 Chat-compatible 类型分开定义，避免字段混淆。
- 所有 unsupported capability 必须显式报错或按配置降级。
- 日志默认脱敏。
- 优先保证 Codex App 实际可用，再逐步追求完整 API 覆盖。
