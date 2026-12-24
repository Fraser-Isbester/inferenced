---
title: Command reference
description: Every command and option.
---

`serve` runs the gateway. `spend` and `ui` read the ledger and work without it.

`--config` works with every command. Without it, the file is [looked for](../configuration/#where-it-is-read-from).

<!-- Generated from --help by labs-cli-docs. Do not edit below. -->

## inferenced

```text wrap
Local LLM inference gateway: meter, enforce, observe

Usage:
  inferenced [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  config      Inspect and manage the inferenced configuration
  help        Help about any command
  install     Install the background gateway service (launchd on macOS, systemd user unit on Linux)
  serve       Run the local inference gateway
  spend       Summarize recorded spend from the local ledger
  ui          Serve the local web dashboard (spend + live requests)
  uninstall   Remove the background gateway service
  version     Print the inferenced version

Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
  -h, --help            help for inferenced

Use "inferenced [command] --help" for more information about a command.
```

## inferenced config

```text wrap
Inspect and manage the inferenced configuration

Usage:
  inferenced config [command]

Available Commands:
  init        Write a starter configuration file
  path        Print the configuration file path in effect
  show        Print the effective configuration as YAML
  validate    Validate the configuration file

Flags:
  -h, --help   help for config

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)

Use "inferenced config [command] --help" for more information about a command.
```

## inferenced config init

```text wrap
Write a starter configuration file

Usage:
  inferenced config init [flags]

Flags:
      --force   overwrite an existing config file
  -h, --help    help for init

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced config path

```text wrap
Print the configuration file path in effect

Usage:
  inferenced config path [flags]

Flags:
  -h, --help   help for path

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced config show

```text wrap
Print the effective configuration as YAML

Usage:
  inferenced config show [flags]

Flags:
  -h, --help   help for show

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced config validate

```text wrap
Validate the configuration file

Usage:
  inferenced config validate [flags]

Flags:
  -h, --help   help for validate

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced install

```text wrap
Install the background gateway service (launchd on macOS, systemd user unit on Linux)

Usage:
  inferenced install [flags]

Flags:
  -h, --help   help for install

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced serve

```text wrap
Run the local inference gateway

Usage:
  inferenced serve [flags]

Flags:
  -h, --help          help for serve
      --port string   TCP port to listen on (overrides config listen address)

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced spend

```text wrap
Summarize recorded spend from the local ledger

Usage:
  inferenced spend [flags]

Flags:
  -h, --help              help for spend
      --period string     reporting period: day, month, or rolling (default "month")
      --since string      explicit period start override (RFC3339 timestamp, YYYY-MM-DD date, or Go duration like 168h)
      --window duration   trailing window for the rolling period (e.g. 168h) (default 168h0m0s)

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced ui

```text wrap
Serve the local web dashboard (spend + live requests)

Usage:
  inferenced ui [flags]

Flags:
  -h, --help       help for ui
      --port int   TCP port the dashboard listens on (default 8788)

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced uninstall

```text wrap
Remove the background gateway service

Usage:
  inferenced uninstall [flags]

Flags:
  -h, --help   help for uninstall

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```

## inferenced version

```text wrap
Print the inferenced version

Usage:
  inferenced version [flags]

Flags:
  -h, --help   help for version

Global Flags:
      --config string   config file path (default: ./inferenced.yaml or $XDG_CONFIG_HOME)
```
