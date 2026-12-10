# 网易云信 AIHub

在 Sokel 中使用网易云信大模型 API 进行对话。所选云信访问令牌决定可用模型，例如云信控制台为该令牌授权的 DeepSeek 模型。

## 配置凭证和模型部署

1. 在云信 AIHub 控制台创建访问令牌，并为它授权需要的模型。
2. 在 Sokel 打开「插件 → 网易云信 AIHub → 凭证」。填写 **API Key**，**Base URL** 默认是 `https://ai.yunxinapi.com/hub/v1`。
3. **对话协议**默认是 `openai`（Chat Completions）。模型和渠道支持 Anthropic Messages 时，也可以填 `anthropic`。凭证检测和模型查询均走 `GET /hub/v1/models`，只验证令牌与模型列表的访问权限。
4. 在「集成 → 模型」编辑或创建模型，添加一条部署。上游插件选「网易云信 AIHub」，固定使用刚建的凭证。上游模型名选择模型列表返回的 ID，或手动填入云信控制台的 AIHub 传参模型代号。
5. 在模型测试台选择该部署，发送一条短消息，确认使用这条云信渠道。

## 请求地址和数据

API Key 随请求发送到凭证指定的 Base URL。模型列表和 Chat Completions 采用 Bearer 鉴权，Anthropic Messages 使用 `x-api-key` 与 `anthropic-version`。对话和部署允许的工具参数会发送到云信。Base URL 填到 `/v1`，客户端会附加接口路径。

所选模型和渠道决定流式对话、函数工具及媒体输入的可用性。若凭证选择了 Anthropic Messages，来自 Sokel OpenAI 入口的请求会转换成 Messages，无法保留语义的 OpenAI 参数会收到明确错误。

[模型查询](https://doc.commsease.com/maas-api/concept/zA0NDE4Nzc?platform=client) · [Chat Completions 示例](https://doc.commsease.com/maas-api/concept/Tk0NjQxNjI?platform=client) · [Anthropic Messages 示例](https://doc.commsease.com/maas-api/concept/zE2MDUwNTk?platform=client)
