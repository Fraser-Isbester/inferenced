---
title: Connect a client
description: The base URL for each API, and how to add any OpenAI-compatible endpoint.
---

Change the client's base URL. Your API key is passed through.

| API | Point the client at |
| --- | --- |
| Anthropic, Claude Code | `ANTHROPIC_BASE_URL=http://127.0.0.1:8766` |
| OpenAI and its SDKs | `OPENAI_BASE_URL=http://127.0.0.1:8766/v1` |
| Claude Code on Vertex AI | `ANTHROPIC_VERTEX_BASE_URL=http://127.0.0.1:8766/v1` |
| Gemini | `http://127.0.0.1:8766`, in the client's own setting |
| Ollama | `http://127.0.0.1:8766`, in the client's own setting |

## Supported requests

| Provider | Requests |
| --- | --- |
| Anthropic | Messages. Token counting (`/v1/messages/count_tokens`) is forwarded and recorded at $0 |
| OpenAI | Chat Completions, Responses, Embeddings |
| Gemini | `generateContent`, `streamGenerateContent` |
| Vertex AI | Gemini, Claude and the OpenAI-style endpoints, sent to the region in the path |
| Ollama | `/api/chat`, `/api/generate`, at no cost |
| OpenAI-compatible | The same three as OpenAI |

Streamed and plain responses both count. A request that no provider recognises gets a 404 and is
not forwarded. That includes side calls some clients make, such as listing OpenAI or Ollama models.

## OpenAI-compatible endpoints

OpenRouter, Groq, vLLM, LM Studio and others need one entry in the
[configuration](../configuration/):

```yaml
providers:
  openai_compatible:
    - { name: openrouter, host: openrouter.ai, base_path: /api/v1 }
    - { name: groq, host: api.groq.com, base_path: /openai/v1 }
```

Then use the same path on the gateway:

```sh
export OPENAI_BASE_URL="http://127.0.0.1:8766/api/v1"   # OpenRouter
```

**Always set `base_path`.** The gateway tells endpoints apart by path, and the longest matching
`base_path` wins. Without one, requests go to OpenAI, carrying the other vendor's key.

If an endpoint's own path is plain `/v1`, as with a local vLLM, setting `base_path: /v1` takes that
path from OpenAI. Only one of the two can be used through a gateway.

```yaml
providers:
  openai_compatible:
    - name: vllm
      host: "localhost:8000"
      base_path: /v1
      scheme: http
      pricing:
        default: { input_per_1m: 0, output_per_1m: 0 }
```

## AWS Bedrock

Pointing a Bedrock client at the gateway does not work. AWS requests are signed for the host they
are sent to, so one signed for the gateway is refused by AWS.

inferenced can meter Bedrock traffic that still carries its real
`bedrock-runtime.<region>.amazonaws.com` host. Something else has to redirect that traffic and
handle its TLS first; inferenced does not include that part. Bedrock requests can be blocked at a
limit but never moved to another model.

## Turn a provider off

```yaml
providers:
  gemini: { enabled: false }
```
