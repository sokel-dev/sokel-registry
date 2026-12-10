# NetEase Yunxin AIHub

Use the NetEase Yunxin AIHub model API for chat in Sokel. The selected AIHub access token determines which models are available, such as the DeepSeek models authorized for that token in the AIHub console.

## Set up your credential and model deployment

1. Create an access token in the AIHub console and grant it access to the models you need.
2. In Sokel, open Plugins, then NetEase Yunxin AIHub, then Credentials. Enter the **API Key**. The default **Base URL** is `https://ai.yunxinapi.com/hub/v1`.
3. The default **Chat protocol** is `openai` (Chat Completions). Use `anthropic` if the selected model and channel support Anthropic Messages. Both protocols use `GET /hub/v1/models` for model discovery and credential checks, which verify token access to the model list.
4. Under Integrations and Models, add a deployment to a new or existing model. Choose NetEase Yunxin AIHub as the provider and pin the new credential. Use a model ID returned by AIHub or enter the logical model ID shown in the AIHub console.
5. In the model playground, select the deployment and send a short message to verify that it uses AIHub.

## Request destinations and data

Sokel sends the API key to the base URL in the credential. Model discovery and Chat Completions use Bearer authentication. Anthropic Messages uses `x-api-key` and `anthropic-version`. AIHub receives chat inputs and any tool definitions the deployment uses. Enter the Base URL through `/v1`. Sokel adds the operation path.

The selected model and channel determine feature support for streaming, function tools, and media input. When an Anthropic Messages credential handles a request from Sokel's OpenAI endpoint, Sokel translates supported fields and returns an explicit error for any field it cannot represent.

[Model discovery](https://doc.commsease.com/maas-api/concept/zA0NDE4Nzc?platform=client) · [Chat Completions example](https://doc.commsease.com/maas-api/concept/Tk0NjQxNjI?platform=client) · [Anthropic Messages example](https://doc.commsease.com/maas-api/concept/zE2MDUwNTk?platform=client)
