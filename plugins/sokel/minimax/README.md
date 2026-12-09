# MiniMax

Use MiniMax for chat, function calling, image and video understanding, and synchronous text-to-speech.

## Set up a model deployment

1. Create a MiniMax API key in the [MiniMax console](https://platform.minimax.io/).
2. Choose **MiniMax** as the model provider and save the key as a Sokel credential. Use `https://api.minimax.io/v1` for global accounts or `https://api.minimaxi.com/v1` for accounts on the China platform. Keep the key and endpoint in the same region.
3. Test the credential to call MiniMax's model directory without generating tokens. Choose an available chat model, such as `MiniMax-M4`, or enter the ID manually if the API account permits it.
4. For speech, create a speech deployment and enter the speech model ID directly, such as `speech-2.8-hd`. The OpenAI-compatible model directory covers chat models.

## Chat and reasoning

Chat supports complete and streaming replies. Image and video input depends on the selected model. When a reply calls a function, Sokel retains MiniMax's reasoning content for the next turn. MiniMax M4 and M3.1 Flash always use thinking. Set the reasoning effort to adjust depth. MiniMax M3 supports turning thinking off. Canonical chat follows MiniMax's fixed sampling settings.

## Speech

Select a system or account voice ID from the voice list, or enter an existing ID. If the voice is blank, the provider uses `English_expressive_narrator`. Choose MP3, WAV or PCM16 wrapped as WAV. Each synthesis request accepts up to 9,999 characters. For emotion, pitch or language guidance, use MiniMax options in the deployment's extra request body, such as `{"voice_setting":{"emotion":"calm"},"language_boost":"auto"}`.

## MiniMax API references

- [Chat Completions](https://platform.minimax.io/docs/api-reference/text-chat-openai)
- [Model list](https://platform.minimax.io/docs/api-reference/models/openai/list-models)
- [Synchronous text-to-speech](https://platform.minimax.io/docs/api-reference/speech-t2a-http)
- [Voice list](https://platform.minimax.io/docs/api-reference/voice-management-get)
