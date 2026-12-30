---
title: Set limits
description: Switch to a cheaper model or block requests when spend reaches a threshold.
---

Limits live in the [configuration file](../configuration/#file-location). This one gives you
$25 a day, moves to cheaper models at $20 and stops at $30:

```yaml
developer: { id: maya, team: platform }

enforcement:
  enabled: true
  limits:
    - { scope: developer, id: maya, period: day, limit_usd: 25, downgrade_at: 0.8, block_at: 1.2 }
  downgrade:
    - { match: opus, to: claude-sonnet-4-5 }
    - { match: sonnet, to: claude-haiku-4-5 }
```

Check it with `inferenced config validate`. A running gateway picks up changes to `enforcement`
within about two seconds. Everything else in the file needs a restart.

If you turned the ledger off with `storage.enabled: false`, restart after turning enforcement on. The
ledger is only opened at startup, and without it every limit sees $0 spent.

## Limit fields

| Field | Meaning |
| --- | --- |
| `scope` | `developer` or `team` |
| `id` | Who it applies to, or `"*"` |
| `period` | `day` and `month` restart on the local calendar. `rolling` looks back over `window` |
| `window` | Required for `rolling`, such as `168h` |
| `limit_usd` | The budget. The thresholds are fractions of it |
| `downgrade_at` | Where requests move to a cheaper model. Must be below `block_at`. Leave out to never do that |
| `block_at` | Where requests stop. 1.0 if left out |

`"*"` is one shared budget, not one each: it adds up everybody's spend on this gateway. To give
people separate budgets, write a limit for each id.

If several limits apply, blocking wins over downgrading.

## Downgrading

The first `downgrade` rule whose `match` appears in the model's name picks the replacement. The
request is then priced as the model that actually ran. If no rule matches, the request goes out
unchanged, and so does every Bedrock request.

The replacement must exist at the same provider: `gpt-4o` cannot become a Claude model.

## Blocking

A blocked request is not sent to the provider. The client gets an error in its own provider's format:

```json wrap
{"error":{"message":"inferenced: developer \"maya\" exceeded $25/day (spent $30.12)","type":"invalid_request_error"},"type":"error"}
```

The status is 402, which agents show as a billing problem. Change it with `block_status`, but avoid
401 and 403, which make Claude Code ask you to log in, and 429, which clients retry.

## Dry run

With `action: warn`, nothing is changed or stopped. The gateway only logs what it would have done:

```yaml
enforcement:
  enabled: true
  action: warn
```

## Caveats

- Spend is counted when a response finishes, so requests already running can go past the limit.
- If the ledger cannot be read, requests are allowed.
- Limits cover what passes through this gateway. Other machines, and clients that
  connect directly, are not counted.
- They use the [cost estimate](../cost/), including its inaccuracies.
