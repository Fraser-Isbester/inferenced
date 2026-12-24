---
title: Get started
description: Install inferenced, connect an agent and check spend.
---

inferenced is one binary. Your agent talks to it instead of the model API; it forwards each request
with your own key and records what came back. No account is needed.

It is early software. See [known inaccuracies](../cost/#known-inaccuracies) before relying on
the cost figures.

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

## Run the gateway

```sh
inferenced serve
```

It listens on `127.0.0.1:8766`. In another terminal, point your agent at it and work as usual:

```sh
export ANTHROPIC_BASE_URL="http://127.0.0.1:8766"
claude
```

Other agents and APIs are on [Connect a client](../clients/).

## Check spend

```sh
inferenced spend --period day
```

```text
inferenced spend  period: day (since 2026-12-23 00:00)

By developer
  DEVELOPER   COST      REQUESTS
  maya        $23.0875  150

By team
  TEAM      COST      REQUESTS
  platform  $23.0875  150

By model
  MODEL              COST      REQUESTS
  claude-opus-4-5    $19.7725  64
  claude-sonnet-4-5  $2.8202   44
  gpt-4o             $0.3139   14
  claude-haiku-4-5   $0.1809   28

TOTAL  $23.0875  150 requests
```

This is real output from sample data. `inferenced ui` shows spend [in a browser](../dashboard/).

## Run as a service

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

- [Connect other clients](../clients/)
- [Set limits](../limits/)
