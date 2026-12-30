---
title: Recorded data
description: What the ledger stores, and how to query, move or disable it.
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

Click a request in the [dashboard](../dashboard/) to see its details. This one is sample data:

![A request open in the live feed, showing its commands, working directory, files and tool calls as JSON](../../assets/request.png)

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

## Queries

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

`input_tokens` includes input read from and written to Anthropic's prompt cache. The cache counts are
used to work out `cost_usd` and are not stored in columns of their own.

The `artifacts` columns are `dedup_key`, `kind`, `source`, `url`, `ref`, `title`, `developer_id`,
`team`, `first_seen_ms` and `request_id`.

## Storage settings

```yaml
storage:
  path: "/var/lib/inferenced/ledger.db"   # or
  enabled: false
```

Limits need the ledger, so a gateway that starts with enforcement on opens it anyway. Old rows are
not deleted. To start over, stop the gateway and delete the file.
