---
title: What is recorded
description: Everything the ledger holds, and how to query or turn it off.
---

Every request is one row in a SQLite file on your machine:
`$XDG_DATA_HOME/inferenced/inferenced.db`, or `~/.local/share/inferenced/inferenced.db`. It is not
sent anywhere unless you [turn on an export](../otel/), which carries only the basics.

Prompts, replies, file contents and keys are not stored. **Shell commands are, exactly as the agent
ran them**, so a secret typed into a command ends up in the ledger. Treat the file like your shell
history.

## Request details

An agent sends the whole conversation with each request, so one request shows what it has done so
far. These are kept as JSON in the `metadata` column:

| Field | Meaning |
| --- | --- |
| `message_count` | Messages in the conversation |
| `tools_available`, `tool_call_counts` | Tools offered, and calls to each |
| `files_read`, `files_edited`, `files_created` | Paths, up to 200 of each |
| `edits` | Edits made |
| `commands` | Shell commands, up to 200 |
| `tool_failures` | Tool calls that failed (Anthropic) |
| `cwd`, `git_repo`, `git_branch` | Where the agent was working (Anthropic) |

Gemini and Ollama requests have only `message_count`.

## Artifacts

When an agent creates something with a link or a name, the `artifacts` table records it once, with
the developer and the request that first showed it.

| Kind | Found in |
| --- | --- |
| `pull_request` | `gh pr create`, `glab mr create` and similar |
| `issue`, `release` | `issue create`, `release create` |
| `commit`, `push`, `branch` | `git` commands |

Links are read from the command's output, so looking at a pull request does not count as making one.
GitHub, GitLab, Bitbucket and Jira links are told apart by the `source` column.

## Query it

```sh
sqlite3 ~/.local/share/inferenced/inferenced.db
```

Spend by day and model:

```sql
SELECT date(ts_unix_ms / 1000, 'unixepoch', 'localtime') AS day,
       model, count(*) AS requests, round(sum(cost_usd), 2) AS usd
FROM events
GROUP BY day, model
ORDER BY day DESC, usd DESC;
```

Pull requests this month:

```sql
SELECT url, developer_id, datetime(first_seen_ms / 1000, 'unixepoch', 'localtime') AS seen
FROM artifacts
WHERE kind = 'pull_request'
  AND first_seen_ms >= 1000 * unixepoch('now', 'localtime', 'start of month', 'utc')
ORDER BY seen DESC;
```

The `events` columns are `request_id`, `ts_unix_ms`, `developer_id`, `team`, `client`, `provider`,
`model`, `stream`, `status`, `input_tokens`, `output_tokens`, `tokens_approximated`, `cost_usd`,
`duration_ms`, `trace_id`, `span_id` and `metadata`. `request_id` starts again with each run of the
gateway, so it is not unique by itself.

## Move it or turn it off

```yaml
storage:
  path: "/var/lib/inferenced/ledger.db"   # or
  enabled: false
```

Limits need the ledger, so turning enforcement on brings it back. Nothing is ever deleted from it; to
start over, stop the gateway and delete the file.
