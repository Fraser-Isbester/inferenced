---
title: Get started
description: Install inferenced, point an agent at it and see what it spends.
---

inferenced is one binary. Your agent talks to it instead of the model API; it forwards each request
with your own key and records what came back. There is no account and no server to run.

It is early software. Read [what the cost leaves out](../cost/#what-it-leaves-out) before you rely
on the numbers.

## Install

With [Homebrew](https://brew.sh) on macOS or Linux:

```sh
brew install --cask fraser-isbester/tap/inferenced
```

Or with the install script, which verifies the release's checksum and puts it in `~/.local/bin`:

```sh
curl -fsSL https://raw.githubusercontent.com/Fraser-Isbester/inferenced/main/install.sh | sh
```

Set `INFERENCED_VERSION` to a tag to pick a release, or `INFERENCED_BIN` to pick the directory.

## Run it

```sh
inferenced serve
```

It listens on `127.0.0.1:8766`. In another terminal, point your agent at it and work as usual:

```sh
export ANTHROPIC_BASE_URL="http://127.0.0.1:8766"
claude
```

Other agents and APIs are on [Connect a client](../clients/).

## See what it cost

```sh
inferenced spend --period day
```

```text
inferenced spend  period: day (since 2026-12-23 00:00)

By model
  MODEL              COST      REQUESTS
  claude-opus-4-5    $19.7725  64
  claude-sonnet-4-5  $2.8202   44
  gpt-4o             $0.3139   14
  claude-haiku-4-5   $0.1809   28

TOTAL  $23.0875  150 requests
```

It also breaks the total down by developer and team. `inferenced ui` shows the same and more [in a
browser](../dashboard/).

## Keep it running

First write a config file where the service will look for it:

```sh
inferenced config init --config ~/.config/inferenced/config.yaml
inferenced install
```

`install` registers a user service that starts at login: launchd on macOS, systemd on Linux. The
service does not run in your directory, so it never sees an `inferenced.yaml` there.

| | macOS | Linux |
| --- | --- | --- |
| Logs | `~/Library/Logs/inferenced/` | `journalctl --user -u inferenced` |
| Remove | `inferenced uninstall` | `inferenced uninstall` |

Run `inferenced install` again after every upgrade. The service points at the exact binary that
installed it, which Homebrew replaces.

While the service is stopped, agents pointed at it cannot reach their model. Unset the base URL to
go direct.

## Next

[Set a limit](../limits/).
