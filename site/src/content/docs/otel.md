---
title: Export to OpenTelemetry
description: Send every request as a span to Grafana, Honeycomb, Datadog or any OTLP collector.
---

```yaml
otel:
  enabled: true
  endpoint: "localhost:4318"
```

Each request becomes one span, sent as OTLP over HTTP. gRPC is not supported.

`endpoint` is a `host:port` or a full URL. A URL with no path is sent to `/v1/traces`; a URL with
a path is used as written.

For a hosted backend, turn TLS on. It is off by default, even for an `https://` endpoint:

```yaml
otel:
  enabled: true
  endpoint: "api.honeycomb.io:443"
  insecure: false
  headers:
    x-honeycomb-team: "YOUR_KEY"
```

If `endpoint` or `headers` is left out, the standard `OTEL_EXPORTER_OTLP_*` variables apply.

## Span attributes

It is named `chat <model>`, comes from the service `inferenced` with the build version as
`service.version`, and has the request's real start and end times. If the client sent a `traceparent` header, the span joins that trace.

| Attribute | Value |
| --- | --- |
| `gen_ai.system`, `provider` | The provider |
| `gen_ai.request.model` | The model, after any downgrade |
| `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens` | Tokens |
| `tokens_approximated` | Whether either count is an estimate |
| `cost_usd` | The [estimated cost](../cost/) |
| `developer`, `team` | Who it is attributed to |
| `http.response.status_code` | The provider's status |
| `duration_ms` | How long it took |

File names, commands and the other [request details](../records/) are not exported.
