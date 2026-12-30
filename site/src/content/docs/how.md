---
title: How it works
description: What happens to a request on its way through the gateway.
---

```text
agent ──► recognise the provider ──► check limits ──► provider
                                                         │
agent ◄──────────── response, as it arrives ◄────────────┤
                                                         └─ copy ──► count ──► ledger, OpenTelemetry
```

1. **Recognise.** The request's host decides the provider, or its path and headers when the host is
   the gateway itself. Unrecognised requests get a 404.
2. **Check limits.** The gateway adds up spend from the ledger. It may [change the model or
   refuse](../limits/).
3. **Forward.** The request goes to the provider over HTTPS with your headers and key. Local
   endpoints such as Ollama use plain HTTP.
4. **Copy.** Each piece of the response goes to the agent as it arrives, and a copy goes to a parser
   for that provider's format. The response is not buffered.
5. **Record.** When the response ends, the tokens are priced and the request is written to the ledger.

## Changes to requests

Without a downgrade, the body is forwarded as it came. The gateway removes the `Accept-Encoding`
header so that it can read the response, unless the header is part of an AWS signature.

## Attribution

`developer.id` and `developer.team` in the config, when set. Otherwise the developer is the first 12
characters of the SHA-256 of the API key, and the team is `unknown`. For Bedrock, the AWS access key
ID is hashed. A request with no key, such as one to a local Ollama, is recorded as `anonymous`. A key
that rotates makes a new developer each time, so set an id if yours does.

## Security

- The gateway and the dashboard listen on localhost and have no authentication. Do not expose either
  to a network without adding both authentication and TLS.
- Keys are cut down in logs and never written to the ledger.
- The only request inferenced makes for itself is for [model prices](../cost/#price-sources).

Report a vulnerability through
[GitHub](https://github.com/Fraser-Isbester/inferenced/security/advisories/new).

## Not supported yet

- Collecting spend from many machines, or sending limits out to them.
- Catching traffic without changing a base URL.
